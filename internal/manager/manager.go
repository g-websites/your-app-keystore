// Package manager 是证书管理的业务核心：协调 keytool、SQLite 记录与磁盘上的
// jks / keystore.properties 文件。
package manager

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"keystore-manager/internal/keytool"
	"keystore-manager/internal/store"
)

const (
	// ExpiringThresholdDays 剩余有效天数不超过该值时标记为「即将过期」。
	ExpiringThresholdDays = 90
	defaultValidityDays   = 10000
	settingKeytoolPath    = "keytool_path"
)

// Manager 组合数据目录、数据库与 keytool。
type Manager struct {
	dataDir    string
	dbPath     string
	st         *store.Store
	ktOverride string
	now        func() time.Time
}

// Stats 为证书状态统计。
type Stats struct {
	Total    int `json:"total"`
	Valid    int `json:"valid"`
	Expiring int `json:"expiring"`
	Expired  int `json:"expired"`
	Missing  int `json:"missing"`
}

// Overview 是首页所需的全部数据。
type Overview struct {
	Certificates    []store.Certificate `json:"certificates"`
	Stats           Stats               `json:"stats"`
	DataDir         string              `json:"dataDir"`
	DBPath          string              `json:"dbPath"`
	KeytoolPath     string              `json:"keytoolPath"`
	KeytoolVersion  string              `json:"keytoolVersion"`
	KeytoolError    string              `json:"keytoolError"`
	KeytoolOverride string              `json:"keytoolOverride"`
	ExpiringDays    int                 `json:"expiringDays"`
	Today           string              `json:"today"`
}

// GenerateRequest 新建证书的入参。
type GenerateRequest struct {
	Name          string `json:"name"`
	ProjectKey    string `json:"projectKey"`
	FileStem      string `json:"fileStem"`
	Alias         string `json:"alias"`
	StorePassword string `json:"storePassword"`
	KeyPassword   string `json:"keyPassword"`
	KeyAlg        string `json:"keyAlg"`
	KeySize       int    `json:"keySize"`
	ValidityDays  int    `json:"validityDays"`
	StoreType     string `json:"storeType"`
	DNameCN       string `json:"dnameCN"`
	DNameOU       string `json:"dnameOU"`
	DNameO        string `json:"dnameO"`
	DNameL        string `json:"dnameL"`
	DNameST       string `json:"dnameST"`
	DNameC        string `json:"dnameC"`
}

// ImportRequest 导入已有密钥库的入参。
type ImportRequest struct {
	SourcePath    string `json:"sourcePath"`
	Name          string `json:"name"`
	ProjectKey    string `json:"projectKey"`
	Alias         string `json:"alias"`
	StorePassword string `json:"storePassword"`
	KeyPassword   string `json:"keyPassword"`
}

// New 打开（或创建）数据目录与数据库。
func New(dataDir string) (*Manager, error) {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("解析数据目录失败：%w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败：%w", err)
	}
	dbPath := filepath.Join(abs, "keystore.db")
	st, err := store.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败：%w", err)
	}
	m := &Manager{dataDir: abs, dbPath: dbPath, st: st, now: time.Now}
	if v, err := st.GetSetting(settingKeytoolPath); err == nil {
		m.ktOverride = v
	}
	return m, nil
}

// Close 关闭数据库。
func (m *Manager) Close() error { return m.st.Close() }

// DataDir 返回数据目录绝对路径。
func (m *Manager) DataDir() string { return m.dataDir }

// DBPath 返回数据库文件路径。
func (m *Manager) DBPath() string { return m.dbPath }

// ---------------------------------------------------------------- 路径与状态

func (m *Manager) absOf(rel string) string {
	return filepath.Join(m.dataDir, filepath.FromSlash(rel))
}

// safePath 将相对路径解析到数据目录内部，拒绝任何越界路径。
func (m *Manager) safePath(rel string) (string, error) {
	rel = strings.TrimSpace(filepath.FromSlash(rel))
	if rel == "" || filepath.IsAbs(rel) {
		return "", errors.New("非法路径")
	}
	abs := filepath.Join(m.dataDir, rel)
	root := m.dataDir + string(os.PathSeparator)
	if !strings.HasPrefix(abs, root) {
		return "", errors.New("路径超出数据目录范围")
	}
	return abs, nil
}

// decorate 为记录补充实时状态：文件是否存在、剩余天数、状态、properties 内容等。
func (m *Manager) decorate(c *store.Certificate, now time.Time) {
	jksPath := m.absOf(c.StoreFile)
	propsPath := m.absOf(c.PropsFile)
	c.AbsPath = jksPath
	c.PropsAbsPath = propsPath
	if _, err := os.Stat(jksPath); err == nil {
		c.FileExists = true
	}
	if _, err := os.Stat(propsPath); err == nil {
		c.PropsExists = true
	}
	c.PropertiesContent = BuildProperties(*c)
	c.DaysLeft = 0
	c.Status = "missing"
	if !c.FileExists {
		return
	}
	if t, err := time.Parse(time.RFC3339, c.NotAfter); err == nil {
		days := int(math.Ceil(t.Sub(now).Hours() / 24))
		c.DaysLeft = days
		switch {
		case days < 0:
			c.Status = "expired"
		case days <= ExpiringThresholdDays:
			c.Status = "expiring"
		default:
			c.Status = "valid"
		}
		return
	}
	// 缺少到期时间时退化为：文件存在即有效
	c.Status = "valid"
}

func applyCertInfo(c *store.Certificate, info *keytool.CertInfo) {
	if info.KeystoreType != "" {
		c.StoreType = strings.ToUpper(info.KeystoreType)
	}
	if info.Alias != "" {
		c.Alias = info.Alias
	}
	c.Serial = info.Serial
	c.SHA1 = info.SHA1
	c.SHA256 = info.SHA256
	c.SigAlg = info.SignatureAlgorithm
	c.KeyDesc = info.PublicKeyAlgorithm
	c.CertVersion = info.Version
	c.Subject = info.Owner
	c.Issuer = info.Issuer
	if !info.NotBefore.IsZero() {
		c.NotBefore = store.NowRFC3339(info.NotBefore)
	}
	if !info.NotAfter.IsZero() {
		c.NotAfter = store.NowRFC3339(info.NotAfter)
	}
	if alg, size := keytool.ParseKeyDesc(info.PublicKeyAlgorithm); size > 0 {
		c.KeyAlg = strings.ToUpper(alg)
		c.KeySize = size
	}
}

func (m *Manager) locateKeytool() (string, error) {
	return keytool.Locate(m.ktOverride)
}

// explainKeytoolError 将 keytool 的英文错误翻译为更直观的中文提示。
func explainKeytoolError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "password was incorrect") || strings.Contains(low, "keystore was tampered"):
		return "密钥库密码错误，或密钥库文件已损坏"
	case strings.Contains(low, "alias") && strings.Contains(low, "does not exist"):
		return "指定的别名在密钥库中不存在"
	case strings.Contains(low, "file does not exist") || strings.Contains(low, "no such file"):
		return "找不到指定的密钥库文件"
	case strings.Contains(low, "password must be at least 6 characters"):
		return "密码长度不能少于 6 位"
	case strings.Contains(low, "different store and key passwords not supported"):
		return "PKCS12 密钥库不支持存储密码与密钥密码不一致"
	case strings.Contains(low, "already exists"):
		return "目标文件已存在"
	case strings.Contains(low, "unrecognized keystore format") || strings.Contains(low, "invalid keystore format"):
		return "文件不是有效的密钥库格式"
	}
	return msg
}

// ---------------------------------------------------------------- 概览 / 设置

// Overview 汇总证书列表、统计与 keytool 状态。
func (m *Manager) Overview() (Overview, error) {
	now := m.now()
	ov := Overview{
		Certificates:    make([]store.Certificate, 0),
		DataDir:         m.dataDir,
		DBPath:          m.dbPath,
		KeytoolOverride: m.ktOverride,
		ExpiringDays:    ExpiringThresholdDays,
		Today:           now.Format("2006-01-02"),
	}
	certs, err := m.st.List()
	if err != nil {
		return ov, fmt.Errorf("读取证书记录失败：%w", err)
	}
	for i := range certs {
		m.decorate(&certs[i], now)
		switch certs[i].Status {
		case "valid":
			ov.Stats.Valid++
		case "expiring":
			ov.Stats.Expiring++
		case "expired":
			ov.Stats.Expired++
		default:
			ov.Stats.Missing++
		}
	}
	ov.Stats.Total = len(certs)
	ov.Certificates = certs

	if kt, err := keytool.Locate(m.ktOverride); err != nil {
		ov.KeytoolError = err.Error()
	} else {
		ov.KeytoolPath = kt
		if v, verr := keytool.Version(kt); verr != nil {
			ov.KeytoolError = "keytool 无法运行：" + explainKeytoolError(verr)
		} else {
			ov.KeytoolVersion = v
		}
	}
	return ov, nil
}

// SetKeytoolPath 保存自定义 keytool 路径；传空字符串表示恢复自动检测。
func (m *Manager) SetKeytoolPath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		if err := m.st.SetSetting(settingKeytoolPath, ""); err != nil {
			return err
		}
		m.ktOverride = ""
		return nil
	}
	resolved, err := keytool.Locate(path)
	if err != nil {
		return err
	}
	if _, err := keytool.Version(resolved); err != nil {
		return fmt.Errorf("指定的 keytool 无法运行：%s", explainKeytoolError(err))
	}
	if err := m.st.SetSetting(settingKeytoolPath, path); err != nil {
		return err
	}
	m.ktOverride = path
	return nil
}

// ---------------------------------------------------------------- 校验与解析辅助

var (
	reProjectKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,39}$`)
	reFileStem   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,59}$`)
	reAlias      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,39}$`)
	reCountry    = regexp.MustCompile(`^[A-Za-z]{2}$`)
)

var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

func validateProjectKey(key string) error {
	if key == "" {
		return errors.New("请填写数据目录名")
	}
	if !reProjectKey.MatchString(key) {
		return errors.New("数据目录名只能包含字母、数字、点、下划线和连字符，且以字母或数字开头（最长 40 位）")
	}
	if reservedNames[strings.ToUpper(key)] {
		return fmt.Errorf("%q 是系统保留名称，不能作为数据目录名", key)
	}
	return nil
}

func validateName(name string) error {
	if name == "" {
		return errors.New("请填写证书名称")
	}
	if utf8.RuneCountInString(name) > 40 {
		return errors.New("证书名称不能超过 40 个字符")
	}
	if strings.ContainsAny(name, "\r\n\t") {
		return errors.New("证书名称不能包含换行或制表符")
	}
	return nil
}

// validatePassword 校验证书密码：既要满足 keytool 的长度要求，也要保证写入
// keystore.properties 后能被 java.util.Properties 正确解析。
func validatePassword(label, p string) error {
	if p == "" {
		return fmt.Errorf("请填写%s", label)
	}
	if len(p) < 6 {
		return fmt.Errorf("%s长度不能少于 6 位", label)
	}
	if len(p) > 64 {
		return fmt.Errorf("%s长度不能超过 64 位", label)
	}
	if strings.TrimSpace(p) != p {
		return fmt.Errorf("%s首尾不能包含空白字符", label)
	}
	for _, r := range p {
		if r < 0x21 || r > 0x7e {
			return fmt.Errorf("%s只能使用可见 ASCII 字符，且不能包含空格", label)
		}
		switch r {
		case '=', ':', '#', '!', '\\', '"', '\'':
			return fmt.Errorf("%s不能包含 = : # ! \\ \" ' 等字符", label)
		}
	}
	return nil
}

func validateDNValue(label, v string) error {
	if v == "" {
		return nil
	}
	if strings.ContainsAny(v, `,=+"\<>;#`) {
		return fmt.Errorf("%s 不能包含 , = + \" \\ < > ; # 等字符", label)
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s 包含非法控制字符", label)
		}
	}
	if strings.TrimSpace(v) != v {
		return fmt.Errorf("%s 首尾不能包含空格", label)
	}
	return nil
}

type dname struct {
	CN, OU, O, L, ST, C string
}

func (d dname) String() string {
	parts := make([]string, 0, 6)
	add := func(k, v string) {
		if v != "" {
			parts = append(parts, k+"="+v)
		}
	}
	add("CN", d.CN)
	add("OU", d.OU)
	add("O", d.O)
	add("L", d.L)
	add("ST", d.ST)
	add("C", d.C)
	return strings.Join(parts, ", ")
}

// trimKeystoreExt 去掉常见的密钥库扩展名。
func trimKeystoreExt(base string) string {
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".jks", ".keystore", ".p12", ".pfx", ".jceks", ".bks":
		return strings.TrimSuffix(base, filepath.Ext(base))
	}
	return base
}

// deriveProjectKey 由文件名推导默认的数据目录名，例如 "accountbook-release" → "accountbook"。
func deriveProjectKey(stem string) string {
	s := strings.ToLower(strings.TrimSpace(stem))
	for _, suffix := range []string{"-release", "_release", "-debug", "_debug", "-sign", "-signing", ".release", ".debug"} {
		if strings.HasSuffix(s, suffix) {
			s = strings.TrimSuffix(s, suffix)
		}
	}
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		return ""
	}
	if out[0] < 'a' || out[0] > 'z' {
		if out[0] < '0' || out[0] > '9' {
			out = "app-" + out
		}
	}
	if len(out) > 40 {
		out = out[:40]
	}
	if !reProjectKey.MatchString(out) {
		return ""
	}
	return out
}

// ---------------------------------------------------------------- 生成

// Generate 生成新的签名证书：调用 keytool 生成 jks，解析证书信息，写入
// keystore.properties 并把记录存入 SQLite。
func (m *Manager) Generate(req GenerateRequest) (store.Certificate, error) {
	var zero store.Certificate

	req.Name = strings.TrimSpace(req.Name)
	req.ProjectKey = strings.TrimSpace(req.ProjectKey)
	req.FileStem = strings.TrimSpace(req.FileStem)
	req.Alias = strings.TrimSpace(req.Alias)
	req.StoreType = strings.ToUpper(strings.TrimSpace(req.StoreType))
	req.KeyAlg = strings.ToUpper(strings.TrimSpace(req.KeyAlg))
	req.DNameCN = strings.TrimSpace(req.DNameCN)
	req.DNameOU = strings.TrimSpace(req.DNameOU)
	req.DNameO = strings.TrimSpace(req.DNameO)
	req.DNameL = strings.TrimSpace(req.DNameL)
	req.DNameST = strings.TrimSpace(req.DNameST)
	req.DNameC = strings.ToUpper(strings.TrimSpace(req.DNameC))

	if req.StoreType == "" {
		req.StoreType = "PKCS12"
	}
	if req.KeyAlg == "" {
		req.KeyAlg = "RSA"
	}
	if req.ValidityDays == 0 {
		req.ValidityDays = defaultValidityDays
	}
	if req.KeySize == 0 {
		if req.KeyAlg == "EC" {
			req.KeySize = 256
		} else {
			req.KeySize = 2048
		}
	}
	// 用户若把 ".jks" 后缀一并填进文件名，自动去掉，避免生成 xxx.jks.jks。
	if strings.HasSuffix(strings.ToLower(req.FileStem), ".jks") {
		req.FileStem = strings.TrimSuffix(req.FileStem, req.FileStem[len(req.FileStem)-4:])
	}

	if err := validateName(req.Name); err != nil {
		return zero, err
	}
	if err := validateProjectKey(req.ProjectKey); err != nil {
		return zero, err
	}
	if req.FileStem == "" {
		return zero, errors.New("请填写 JKS 文件名")
	}
	if !reFileStem.MatchString(req.FileStem) {
		return zero, errors.New("JKS 文件名只能包含字母、数字、点、下划线和连字符，且以字母或数字开头（最长 60 位）")
	}
	if req.Alias == "" {
		return zero, errors.New("请填写密钥别名（alias）")
	}
	if !reAlias.MatchString(req.Alias) {
		return zero, errors.New("别名只能包含字母、数字、点、下划线和连字符，且以字母或数字开头（最长 40 位）")
	}
	if req.StoreType != "PKCS12" && req.StoreType != "JKS" {
		return zero, errors.New("密钥库类型仅支持 PKCS12 或 JKS")
	}
	if req.KeyAlg != "RSA" && req.KeyAlg != "EC" {
		return zero, errors.New("密钥算法仅支持 RSA 或 EC")
	}
	if req.KeyAlg == "RSA" && req.KeySize != 2048 && req.KeySize != 3072 && req.KeySize != 4096 {
		return zero, errors.New("RSA 密钥长度仅支持 2048 / 3072 / 4096")
	}
	if req.KeyAlg == "EC" && req.KeySize != 256 && req.KeySize != 384 && req.KeySize != 521 {
		return zero, errors.New("EC 密钥长度仅支持 256 / 384 / 521")
	}
	if req.ValidityDays < 1 || req.ValidityDays > 36500 {
		return zero, errors.New("有效期天数需在 1 ~ 36500 之间")
	}
	if err := validatePassword("存储密码", req.StorePassword); err != nil {
		return zero, err
	}
	if req.KeyPassword == "" {
		req.KeyPassword = req.StorePassword
	}
	if err := validatePassword("密钥密码", req.KeyPassword); err != nil {
		return zero, err
	}
	if req.StoreType == "PKCS12" && req.KeyPassword != req.StorePassword {
		return zero, errors.New("PKCS12 密钥库的密钥密码必须与存储密码一致")
	}

	dn := dname{CN: req.DNameCN, OU: req.DNameOU, O: req.DNameO, L: req.DNameL, ST: req.DNameST, C: req.DNameC}
	if dn.CN == "" {
		return zero, errors.New("请填写证书主题的 CN（通用名称）")
	}
	for _, item := range []struct{ label, val string }{
		{"CN", dn.CN}, {"OU", dn.OU}, {"O", dn.O}, {"L", dn.L}, {"ST", dn.ST}, {"C", dn.C},
	} {
		if err := validateDNValue(item.label, item.val); err != nil {
			return zero, err
		}
	}
	if dn.C != "" && !reCountry.MatchString(dn.C) {
		return zero, errors.New("国家代码 C 必须为 2 位字母（如 CN）")
	}

	// 目录 / 记录冲突检查
	if existing, err := m.st.GetByProjectKey(req.ProjectKey); err != nil {
		return zero, err
	} else if existing != nil {
		return zero, fmt.Errorf("数据目录 %q 已被证书「%s」占用，请更换数据目录名", req.ProjectKey, existing.Name)
	}
	projectDir := filepath.Join(m.dataDir, req.ProjectKey)
	if entries, err := os.ReadDir(projectDir); err == nil && len(entries) > 0 {
		return zero, fmt.Errorf("目录 data/%s 已存在且不为空，请更换数据目录名", req.ProjectKey)
	}

	kt, err := m.locateKeytool()
	if err != nil {
		return zero, err
	}

	jksRel := req.ProjectKey + "/keystore/" + req.FileStem + ".jks"
	propsRel := req.ProjectKey + "/keystore.properties"
	jksPath, err := m.safePath(jksRel)
	if err != nil {
		return zero, err
	}
	propsPath, err := m.safePath(propsRel)
	if err != nil {
		return zero, err
	}
	if _, err := os.Stat(jksPath); err == nil {
		return zero, fmt.Errorf("目标文件已存在：data/%s", jksRel)
	}
	if err := os.MkdirAll(filepath.Dir(jksPath), 0o755); err != nil {
		return zero, fmt.Errorf("创建目录失败：%w", err)
	}

	start := m.now()
	genErr := keytool.Generate(kt, keytool.GenerateOptions{
		KeystorePath:  jksPath,
		StoreType:     req.StoreType,
		StorePassword: req.StorePassword,
		KeyPassword:   req.KeyPassword,
		Alias:         req.Alias,
		KeyAlg:        req.KeyAlg,
		KeySize:       req.KeySize,
		ValidityDays:  req.ValidityDays,
		DNAME:         dn.String(),
	})
	if genErr != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		return zero, fmt.Errorf("生成证书失败：%s", explainKeytoolError(genErr))
	}

	now := m.now()
	c := store.Certificate{
		Name:          req.Name,
		ProjectKey:    req.ProjectKey,
		FileStem:      req.FileStem,
		StoreFile:     jksRel,
		PropsFile:     propsRel,
		Alias:         req.Alias,
		StorePassword: req.StorePassword,
		KeyPassword:   req.KeyPassword,
		KeyAlg:        req.KeyAlg,
		KeySize:       req.KeySize,
		ValidityDays:  req.ValidityDays,
		DNameCN:       dn.CN,
		DNameOU:       dn.OU,
		DNameO:        dn.O,
		DNameL:        dn.L,
		DNameST:       dn.ST,
		DNameC:        dn.C,
		StoreType:     req.StoreType,
		Subject:       dn.String(),
		Issuer:        dn.String(),
		NotBefore:     store.NowRFC3339(start),
		NotAfter:      store.NowRFC3339(start.AddDate(0, 0, req.ValidityDays)),
		CreatedAt:     store.NowRFC3339(now),
		UpdatedAt:     store.NowRFC3339(now),
	}

	// 回读 keytool 输出，写入真实指纹与有效起止时间；解析失败时使用上面的回退值。
	if info, ierr := keytool.Inspect(kt, jksPath, req.StorePassword, req.Alias); ierr == nil {
		applyCertInfo(&c, info)
	}

	if err := writePropertiesFile(propsPath, c); err != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		return zero, err
	}
	if _, err := m.st.Insert(&c); err != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		_ = os.Remove(propsPath)
		return zero, err
	}

	out := c
	m.decorate(&out, m.now())
	return out, nil
}

// cleanupProjectDir 生成/导入失败时清理本次创建的文件与空目录。
func (m *Manager) cleanupProjectDir(projectDir, jksPath string) {
	if jksPath != "" {
		_ = os.Remove(jksPath)
		_ = os.Remove(filepath.Dir(jksPath))
	}
	_ = os.Remove(filepath.Join(projectDir, "keystore.properties"))
	_ = os.Remove(projectDir)
}

// ---------------------------------------------------------------- 导入

// Import 将已有密钥库文件（如历史生成的 xxx-release.jks）导入数据目录：
// 复制到 data/<目录>/keystore/，生成 keystore.properties 并登记到 SQLite。
// 原始文件保持不变。
func (m *Manager) Import(req ImportRequest) (store.Certificate, error) {
	var zero store.Certificate

	src := strings.TrimSpace(strings.Trim(req.SourcePath, `"`))
	if src == "" {
		return zero, errors.New("请选择要导入的密钥库文件")
	}
	srcAbs, err := filepath.Abs(src)
	if err != nil {
		return zero, fmt.Errorf("解析文件路径失败：%w", err)
	}
	fi, err := os.Stat(srcAbs)
	if err != nil {
		return zero, fmt.Errorf("找不到要导入的文件：%s", srcAbs)
	}
	if fi.IsDir() {
		return zero, errors.New("请选择密钥库文件，而不是文件夹")
	}
	if req.StorePassword == "" {
		return zero, errors.New("请填写已有密钥库的存储密码")
	}
	keyPassword := req.KeyPassword
	if keyPassword == "" {
		keyPassword = req.StorePassword
	}

	kt, err := m.locateKeytool()
	if err != nil {
		return zero, err
	}
	info, err := keytool.Inspect(kt, srcAbs, req.StorePassword, strings.TrimSpace(req.Alias))
	if err != nil {
		return zero, fmt.Errorf("读取密钥库失败：%s", explainKeytoolError(err))
	}
	if info.EntryType != "PrivateKeyEntry" {
		return zero, fmt.Errorf("条目 %q 的类型是 %s，不是私钥条目（PrivateKeyEntry），不能用于应用签名", info.Alias, info.EntryType)
	}

	alias := info.Alias
	storeType := strings.ToUpper(info.KeystoreType)
	if storeType == "" {
		storeType = "PKCS12"
	}
	// PKCS12 只支持存储密码与密钥密码一致。
	if storeType == "PKCS12" {
		keyPassword = req.StorePassword
	}

	stem := trimKeystoreExt(filepath.Base(srcAbs))
	if !reFileStem.MatchString(stem) {
		return zero, fmt.Errorf("文件名 %q 不符合要求：文件名主体只能包含字母、数字、点、下划线和连字符", filepath.Base(srcAbs))
	}

	projectKey := strings.TrimSpace(req.ProjectKey)
	if projectKey == "" {
		projectKey = deriveProjectKey(stem)
		if projectKey == "" {
			return zero, errors.New("无法从文件名推导数据目录名，请手动填写数据目录")
		}
	}
	if err := validateProjectKey(projectKey); err != nil {
		return zero, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = projectKey
	}
	if err := validateName(name); err != nil {
		return zero, err
	}

	if existing, err := m.st.GetByProjectKey(projectKey); err != nil {
		return zero, err
	} else if existing != nil {
		return zero, fmt.Errorf("数据目录 %q 已被证书「%s」占用，请更换数据目录名或证书名称", projectKey, existing.Name)
	}
	projectDir := filepath.Join(m.dataDir, projectKey)
	if entries, err := os.ReadDir(projectDir); err == nil && len(entries) > 0 {
		return zero, fmt.Errorf("目录 data/%s 已存在且不为空，请更换数据目录名", projectKey)
	}

	jksRel := projectKey + "/keystore/" + stem + ".jks"
	propsRel := projectKey + "/keystore.properties"
	jksPath, err := m.safePath(jksRel)
	if err != nil {
		return zero, err
	}
	propsPath, err := m.safePath(propsRel)
	if err != nil {
		return zero, err
	}
	if err := os.MkdirAll(filepath.Dir(jksPath), 0o755); err != nil {
		return zero, fmt.Errorf("创建目录失败：%w", err)
	}
	if err := copyFile(srcAbs, jksPath); err != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		return zero, fmt.Errorf("复制密钥库文件失败：%w", err)
	}

	now := m.now()
	dn := keytool.ParseDN(info.Owner)
	keyAlg, keySize := keytool.ParseKeyDesc(info.PublicKeyAlgorithm)
	validity := 0
	if !info.NotBefore.IsZero() && !info.NotAfter.IsZero() {
		validity = int(math.Round(info.NotAfter.Sub(info.NotBefore).Hours() / 24))
		if validity < 0 {
			validity = 0
		}
	}

	c := store.Certificate{
		Name:          name,
		ProjectKey:    projectKey,
		FileStem:      stem,
		StoreFile:     jksRel,
		PropsFile:     propsRel,
		Alias:         alias,
		StorePassword: req.StorePassword,
		KeyPassword:   keyPassword,
		KeyAlg:        strings.ToUpper(keyAlg),
		KeySize:       keySize,
		ValidityDays:  validity,
		DNameCN:       dn["CN"],
		DNameOU:       dn["OU"],
		DNameO:        dn["O"],
		DNameL:        dn["L"],
		DNameST:       dn["ST"],
		DNameC:        dn["C"],
		StoreType:     storeType,
		CreatedAt:     store.NowRFC3339(now),
		UpdatedAt:     store.NowRFC3339(now),
	}
	applyCertInfo(&c, info)

	if err := writePropertiesFile(propsPath, c); err != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		return zero, err
	}
	if _, err := m.st.Insert(&c); err != nil {
		m.cleanupProjectDir(projectDir, jksPath)
		_ = os.Remove(propsPath)
		return zero, err
	}

	out := c
	m.decorate(&out, m.now())
	return out, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

// ---------------------------------------------------------------- 校验 / 重写 / 删除 / 打开目录

// Refresh 重新调用 keytool 读取证书文件，刷新指纹、有效期等信息。
func (m *Manager) Refresh(id int64) (store.Certificate, error) {
	var zero store.Certificate
	c, err := m.st.Get(id)
	if err != nil {
		return zero, err
	}
	jksPath := m.absOf(c.StoreFile)
	if _, err := os.Stat(jksPath); err != nil {
		return zero, fmt.Errorf("证书文件不存在：%s", jksPath)
	}
	kt, err := m.locateKeytool()
	if err != nil {
		return zero, err
	}
	info, err := keytool.Inspect(kt, jksPath, c.StorePassword, c.Alias)
	if err != nil {
		return zero, fmt.Errorf("校验证书失败：%s", explainKeytoolError(err))
	}
	applyCertInfo(c, info)
	c.UpdatedAt = store.NowRFC3339(m.now())
	if err := m.st.Update(c); err != nil {
		return zero, fmt.Errorf("保存记录失败：%w", err)
	}
	out := *c
	m.decorate(&out, m.now())
	return out, nil
}

// RewriteProperties 依据数据库中的记录重新生成 keystore.properties。
func (m *Manager) RewriteProperties(id int64) (store.Certificate, error) {
	var zero store.Certificate
	c, err := m.st.Get(id)
	if err != nil {
		return zero, err
	}
	propsPath, err := m.safePath(c.PropsFile)
	if err != nil {
		return zero, err
	}
	if err := os.MkdirAll(filepath.Dir(propsPath), 0o755); err != nil {
		return zero, err
	}
	if err := writePropertiesFile(propsPath, *c); err != nil {
		return zero, err
	}
	out := *c
	m.decorate(&out, m.now())
	return out, nil
}

// Delete 删除证书记录；deleteFiles 为 true 时同时删除 jks 与 keystore.properties 文件。
func (m *Manager) Delete(id int64, deleteFiles bool) error {
	c, err := m.st.Get(id)
	if err != nil {
		return err
	}
	if deleteFiles {
		paths := make([]string, 0, 2)
		if p, err := m.safePath(c.StoreFile); err == nil {
			paths = append(paths, p)
		}
		if p, err := m.safePath(c.PropsFile); err == nil {
			paths = append(paths, p)
		}
		for _, p := range paths {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("删除文件失败 %s：%w", p, err)
			}
		}
		// 仅当目录为空时才会被移除
		if p, err := m.safePath(c.StoreFile); err == nil {
			_ = os.Remove(filepath.Dir(p))
		}
		_ = os.Remove(filepath.Join(m.dataDir, c.ProjectKey))
	}
	if err := m.st.Delete(id); err != nil {
		return err
	}
	return nil
}

// OpenFolder 在系统文件管理器中打开数据目录（projectKey 非空时打开对应的子目录）。
func (m *Manager) OpenFolder(projectKey string) error {
	target := m.dataDir
	projectKey = strings.TrimSpace(projectKey)
	if projectKey != "" && reProjectKey.MatchString(projectKey) {
		p := filepath.Join(m.dataDir, projectKey)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			target = p
		}
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开目录失败：%w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}