// Package keytool 封装对 JDK keytool 命令行工具的调用：
// 定位可执行文件、生成密钥对/自签名证书、读取并解析证书信息。
package keytool

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// localeArgs 强制 keytool 以英文 + UTC + UTF-8 输出，保证不同 JDK/系统下输出稳定可解析。
var localeArgs = []string{
	"-J-Duser.language=en",
	"-J-Duser.country=US",
	"-J-Duser.timezone=UTC",
	"-J-Dstdout.encoding=UTF-8",
	"-J-Dstderr.encoding=UTF-8",
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "keytool.exe"
	}
	return "keytool"
}

// CmdError 表示 keytool 执行失败，Output 为合并后的标准输出与标准错误。
type CmdError struct {
	Output string
	Err    error
}

func (e *CmdError) Error() string {
	if line := extractErrorLine(e.Output); line != "" {
		return line
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "keytool 执行失败"
}

func (e *CmdError) Unwrap() error { return e.Err }

// extractErrorLine 从 keytool 输出中挑出最有代表性的一行错误信息。
func extractErrorLine(out string) string {
	lines := strings.Split(out, "\n")
	var fallback string
	for _, raw := range lines {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		low := strings.ToLower(line)
		if strings.Contains(low, "keytool error") {
			line = strings.TrimSpace(line[strings.Index(low, "keytool error")+len("keytool error"):])
			line = strings.TrimLeft(line, ":： ")
			if line != "" {
				return line
			}
			continue
		}
		if strings.Contains(low, "error") || strings.Contains(line, "错误") {
			fallback = line
		}
		if strings.HasPrefix(line, "Illegal option") || strings.HasPrefix(line, "非法选项") {
			fallback = line
		}
	}
	if fallback != "" {
		return fallback
	}
	for i := len(lines) - 1; i >= 0; i-- {
		if s := strings.TrimSpace(lines[i]); s != "" {
			return s
		}
	}
	return ""
}

// decodeOutput 兼容 UTF-8 与中文 Windows 下 GBK 输出。
func decodeOutput(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(b) {
		return string(b)
	}
	decoded, err := io.ReadAll(transform.NewReader(bytes.NewReader(b), simplifiedchinese.GBK.NewDecoder()))
	if err == nil {
		return string(decoded)
	}
	return strings.ToValidUTF8(string(b), "")
}

// run 执行 keytool 并合并 stdout/stderr；不提供 stdin，避免 keytool 等待交互输入而挂起。
func run(keytoolPath string, args ...string) (string, error) {
	cmd := exec.Command(keytoolPath, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	cmd.Stdin = nil
	err := cmd.Run()
	out := decodeOutput(buf.Bytes())
	if err != nil {
		return out, &CmdError{Output: out, Err: err}
	}
	return out, nil
}

// Locate 查找 keytool 可执行文件。
// explicit 可为空、keytool 可执行文件路径、其所在目录，或 JDK 根目录（JAVA_HOME）。
// 查找顺序：explicit → 环境变量 KEYTOOL_PATH → 环境变量 JAVA_HOME → PATH。
func Locate(explicit string) (string, error) {
	resolve := func(p string) (string, bool) {
		p = strings.TrimSpace(strings.Trim(p, `"`))
		if p == "" {
			return "", false
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
		candidates := []string{
			filepath.Join(p, exeName()),
			filepath.Join(p, "bin", exeName()),
		}
		for _, cand := range candidates {
			if info, err := os.Stat(cand); err == nil && !info.IsDir() {
				return cand, true
			}
		}
		return "", false
	}

	if strings.TrimSpace(explicit) != "" {
		if p, ok := resolve(explicit); ok {
			return p, nil
		}
		return "", fmt.Errorf("未找到指定的 keytool：%s", explicit)
	}
	if v := os.Getenv("KEYTOOL_PATH"); v != "" {
		if p, ok := resolve(v); ok {
			return p, nil
		}
	}
	if v := os.Getenv("JAVA_HOME"); v != "" {
		if p, ok := resolve(v); ok {
			return p, nil
		}
	}
	if p, err := exec.LookPath(exeName()); err == nil {
		if abs, err := filepath.Abs(p); err == nil {
			return abs, nil
		}
		return p, nil
	}
	return "", errors.New("未找到 keytool：请先安装 JDK，配置 JAVA_HOME / PATH，或在「设置」中指定 keytool 路径")
}

// Version 返回 keytool 所属 JDK 的版本描述，例如 openjdk version "27.0.1.0.3" 2026-10-25。
func Version(keytoolPath string) (string, error) {
	out, err := run(keytoolPath, "-J-version")
	if err != nil {
		return "", err
	}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToLower(line), "version") {
			return line, nil
		}
	}
	for _, raw := range strings.Split(out, "\n") {
		if line := strings.TrimSpace(raw); line != "" {
			return line, nil
		}
	}
	return "", errors.New("无法读取 keytool 版本信息")
}

// GenerateOptions 生成密钥对与自签名证书的参数。
type GenerateOptions struct {
	KeystorePath  string
	StoreType     string // PKCS12 / JKS
	StorePassword string
	KeyPassword   string
	Alias         string
	KeyAlg        string // RSA / EC
	KeySize       int
	ValidityDays  int
	DNAME         string
}

// Generate 调用 keytool -genkeypair 生成密钥库（jks 文件）。
func Generate(keytoolPath string, o GenerateOptions) error {
	args := make([]string, 0, len(localeArgs)+24)
	args = append(args, localeArgs...)
	args = append(args,
		"-genkeypair",
		"-keystore", o.KeystorePath,
		"-storetype", o.StoreType,
		"-storepass", o.StorePassword,
		"-alias", o.Alias,
		"-keyalg", o.KeyAlg,
		"-keysize", strconv.Itoa(o.KeySize),
		"-validity", strconv.Itoa(o.ValidityDays),
		"-dname", o.DNAME,
	)
	// PKCS12 要求密钥密码与存储密码一致，此时无需也不应再单独传入 -keypass。
	if o.KeyPassword != "" && o.KeyPassword != o.StorePassword {
		args = append(args, "-keypass", o.KeyPassword)
	}
	_, err := run(keytoolPath, args...)
	return err
}

// CertInfo 是从 keytool -list -v 解析出的证书条目信息。
type CertInfo struct {
	KeystoreType       string
	Alias              string
	EntryType          string
	CreationDate       string
	Owner              string
	Issuer             string
	Serial             string
	NotBefore          time.Time
	NotAfter           time.Time
	SHA1               string
	SHA256             string
	SignatureAlgorithm string
	PublicKeyAlgorithm string
	Version            string
}

// Inspect 读取密钥库信息。alias 为空时读取第一个条目。
func Inspect(keytoolPath, keystorePath, storePassword, alias string) (*CertInfo, error) {
	args := make([]string, 0, len(localeArgs)+10)
	args = append(args, localeArgs...)
	args = append(args, "-list", "-v", "-keystore", keystorePath, "-storepass", storePassword)
	if strings.TrimSpace(alias) != "" {
		args = append(args, "-alias", strings.TrimSpace(alias))
	}
	out, err := run(keytoolPath, args...)
	if err != nil {
		return nil, err
	}
	info, err := ParseListVerbose(out)
	if err != nil {
		return nil, fmt.Errorf("解析 keytool 输出失败：%w", err)
	}
	return info, nil
}