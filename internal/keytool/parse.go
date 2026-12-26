package keytool

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// ParseListVerbose 解析英文 locale + UTC 的 `keytool -list -v` 输出（取第一个条目）。
//
// 期望输出形如：
//
//	Keystore type: PKCS12
//	Keystore provider: SUN
//
//	Your keystore contains 1 entry
//
//	Alias name: accountbook
//	Creation date: Dec 17, 2026
//	Entry type: PrivateKeyEntry
//	Certificate chain length: 1
//	Certificate[1]:
//	Owner: CN=xxx, O=xxx, C=CN
//	Issuer: CN=xxx, O=xxx, C=CN
//	Serial number: 7501a26ed0395e8e
//	Valid from: Thu Dec 17 08:10:28 UTC 2026 until: Mon May 04 08:10:28 UTC 2054
//	Certificate fingerprints:
//		 SHA1: 6D:D4:...
//		 SHA256: 5A:C3:...
//	Signature algorithm name: SHA384withRSA
//	Subject Public Key Algorithm: 2048-bit RSA key
//	Version: 3
func ParseListVerbose(out string) (*CertInfo, error) {
	info := &CertInfo{}
	entryStarted := false
	inExtensions := false

	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "Extensions:") {
			// 扩展区块里有很多 "key: value" 形式的内容，直接跳过，避免误解析。
			inExtensions = true
			continue
		}
		if inExtensions {
			continue
		}
		if strings.HasPrefix(line, "Alias name:") {
			if entryStarted {
				// 只需第一个条目
				break
			}
			entryStarted = true
			info.Alias = strings.TrimSpace(strings.TrimPrefix(line, "Alias name:"))
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "Keystore type":
			if info.KeystoreType == "" {
				info.KeystoreType = val
			}
		case "Creation date":
			if info.CreationDate == "" {
				info.CreationDate = val
			}
		case "Entry type":
			info.EntryType = val
		case "Owner":
			if info.Owner == "" {
				info.Owner = val
			}
		case "Issuer":
			if info.Issuer == "" {
				info.Issuer = val
			}
		case "Serial number":
			info.Serial = strings.ToLower(val)
		case "Valid from":
			// 形如 "Thu Dec 17 08:10:28 UTC 2026 until: Mon May 04 08:10:28 UTC 2054"
			if i := strings.Index(val, " until: "); i >= 0 {
				if t, err := parseKeytoolTime(val[:i]); err == nil {
					info.NotBefore = t
				}
				if t, err := parseKeytoolTime(val[i+len(" until: "):]); err == nil {
					info.NotAfter = t
				}
			}
		case "SHA1", "SHA-1":
			if info.SHA1 == "" {
				info.SHA1 = strings.ToUpper(val)
			}
		case "SHA256", "SHA-256":
			if info.SHA256 == "" {
				info.SHA256 = strings.ToUpper(val)
			}
		case "Signature algorithm name":
			info.SignatureAlgorithm = val
		case "Subject Public Key Algorithm":
			info.PublicKeyAlgorithm = val
		case "Version":
			if info.Version == "" {
				info.Version = val
			}
		}
	}

	if info.SHA256 == "" && info.Alias == "" && info.Owner == "" {
		return nil, errors.New("输出中未找到证书信息")
	}
	return info, nil
}

// parseKeytoolTime 解析 Java Date.toString 在 UTC 下的格式：Thu Dec 17 08:10:28 UTC 2026
func parseKeytoolTime(s string) (time.Time, error) {
	s = strings.Join(strings.Fields(s), " ")
	layouts := []string{
		"Mon Jan 02 15:04:05 MST 2006",
		"Mon Jan 2 15:04:05 MST 2006",
	}
	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

// ParseCreationDate 解析 "Dec 17, 2026" 形式的创建日期（UTC）。
func ParseCreationDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"Jan 2, 2006", "Jan 02, 2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ParseDN 解析 X.500 主题字符串（如 "CN=Foo, O=Bar, C=CN"），返回大写属性键到值的映射。
// 支持反斜杠转义（如 "CN=A\, B"）。
func ParseDN(dn string) map[string]string {
	res := map[string]string{}
	var parts []string
	var cur strings.Builder
	escaped := false
	for _, r := range dn {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case ',':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	parts = append(parts, cur.String())
	for _, p := range parts {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		k = strings.ToUpper(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k != "" && v != "" {
			res[k] = v
		}
	}
	return res
}

var reKeyDesc = regexp.MustCompile(`^(\d+)-bit\s+([A-Za-z0-9]+)\s+key`)

// ParseKeyDesc 解析 "2048-bit RSA key" / "256-bit EC key" 之类的公钥描述。
func ParseKeyDesc(desc string) (alg string, size int) {
	if m := reKeyDesc.FindStringSubmatch(strings.TrimSpace(desc)); len(m) == 3 {
		n := 0
		for _, c := range m[1] {
			n = n*10 + int(c-'0')
		}
		return strings.ToUpper(m[2]), n
	}
	return strings.TrimSpace(desc), 0
}