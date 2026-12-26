package keytool

import (
	"testing"
	"time"
)

const sampleVerbose = "Keystore type: PKCS12\r\n" +
	"Keystore provider: SUN\r\n" +
	"\r\n" +
	"Your keystore contains 1 entry\r\n" +
	"\r\n" +
	"Alias name: accountbook\r\n" +
	"Creation date: Dec 17, 2026\r\n" +
	"Entry type: PrivateKeyEntry\r\n" +
	"Certificate chain length: 1\r\n" +
	"Certificate[1]:\r\n" +
	"Owner: CN=XiaoXiao Software CangBaoGe, O=XiaoXiao Software CangBaoGe, C=CN\r\n" +
	"Issuer: CN=XiaoXiao Software CangBaoGe, O=XiaoXiao Software CangBaoGe, C=CN\r\n" +
	"Serial number: 7501a26ed0395e8e\r\n" +
	"Valid from: Thu Dec 17 08:10:28 UTC 2026 until: Mon May 04 08:10:28 UTC 2054\r\n" +
	"Certificate fingerprints:\r\n" +
	"\t SHA1: 6D:D4:A0:7A:91:67:88:E9:ED:88:56:80:67:D5:0E:1D:0D:AC:17:26\r\n" +
	"\t SHA256: 5A:C3:1A:95:A1:48:D0:D2:88:20:B0:CA:7D:D1:1F:8A:62:E1:F8:1A:92:FE:F5:85:58:21:BE:29:D3:D1:85:90\r\n" +
	"Signature algorithm name: SHA384withRSA\r\n" +
	"Subject Public Key Algorithm: 2048-bit RSA key\r\n" +
	"Version: 3\r\n" +
	"\r\n" +
	"Extensions: \r\n" +
	"#1: ObjectId: 2.5.29.14 Criticality=false\r\n" +
	"SubjectKeyIdentifier [\r\n" +
	"KeyIdentifier [\r\n" +
	"0000: 4F 8A 5F 53 C8 CE 05 C9   97 0E FB 14 FD 8A C7 E2\r\n" +
	"]\r\n" +
	"]\r\n"

func TestParseListVerbose(t *testing.T) {
	info, err := ParseListVerbose(sampleVerbose)
	if err != nil {
		t.Fatalf("ParseListVerbose: %v", err)
	}
	if info.KeystoreType != "PKCS12" {
		t.Errorf("KeystoreType = %q", info.KeystoreType)
	}
	if info.Alias != "accountbook" {
		t.Errorf("Alias = %q", info.Alias)
	}
	if info.EntryType != "PrivateKeyEntry" {
		t.Errorf("EntryType = %q", info.EntryType)
	}
	if info.Owner != "CN=XiaoXiao Software CangBaoGe, O=XiaoXiao Software CangBaoGe, C=CN" {
		t.Errorf("Owner = %q", info.Owner)
	}
	if info.Serial != "7501a26ed0395e8e" {
		t.Errorf("Serial = %q", info.Serial)
	}
	if info.SHA256 != "5A:C3:1A:95:A1:48:D0:D2:88:20:B0:CA:7D:D1:1F:8A:62:E1:F8:1A:92:FE:F5:85:58:21:BE:29:D3:D1:85:90" {
		t.Errorf("SHA256 = %q", info.SHA256)
	}
	if info.SHA1 != "6D:D4:A0:7A:91:67:88:E9:ED:88:56:80:67:D5:0E:1D:0D:AC:17:26" {
		t.Errorf("SHA1 = %q", info.SHA1)
	}
	if info.SignatureAlgorithm != "SHA384withRSA" {
		t.Errorf("SignatureAlgorithm = %q", info.SignatureAlgorithm)
	}
	if info.PublicKeyAlgorithm != "2048-bit RSA key" {
		t.Errorf("PublicKeyAlgorithm = %q", info.PublicKeyAlgorithm)
	}
	if info.Version != "3" {
		t.Errorf("Version = %q", info.Version)
	}
	wantBefore := time.Date(2026, 12, 17, 8, 10, 28, 0, time.UTC)
	wantAfter := time.Date(2054, 5, 4, 8, 10, 28, 0, time.UTC)
	if !info.NotBefore.Equal(wantBefore) {
		t.Errorf("NotBefore = %v, want %v", info.NotBefore, wantBefore)
	}
	if !info.NotAfter.Equal(wantAfter) {
		t.Errorf("NotAfter = %v, want %v", info.NotAfter, wantAfter)
	}
}

func TestParseListVerboseError(t *testing.T) {
	if _, err := ParseListVerbose("keytool error: java.io.IOException: keystore password was incorrect"); err == nil {
		t.Fatal("expected error for output without certificate info")
	}
}

func TestParseDN(t *testing.T) {
	dn := ParseDN(`CN=Foo\, Bar, OU=Dev, O=Example Inc., L=City, ST=State, C=CN`)
	if dn["CN"] != "Foo, Bar" {
		t.Errorf("CN = %q", dn["CN"])
	}
	if dn["OU"] != "Dev" || dn["O"] != "Example Inc." || dn["L"] != "City" || dn["ST"] != "State" || dn["C"] != "CN" {
		t.Errorf("unexpected DN map: %#v", dn)
	}
}

func TestParseKeyDesc(t *testing.T) {
	cases := []struct {
		in   string
		alg  string
		size int
	}{
		{"2048-bit RSA key", "RSA", 2048},
		{"4096-bit RSA key", "RSA", 4096},
		{"256-bit EC key", "EC", 256},
		{"384-bit EC key", "EC", 384},
	}
	for _, c := range cases {
		alg, size := ParseKeyDesc(c.in)
		if alg != c.alg || size != c.size {
			t.Errorf("ParseKeyDesc(%q) = (%q, %d), want (%q, %d)", c.in, alg, size, c.alg, c.size)
		}
	}
}

func TestParseCreationDate(t *testing.T) {
	got, ok := ParseCreationDate("Dec 17, 2026")
	if !ok || got.Year() != 2026 || got.Month() != time.December || got.Day() != 17 {
		t.Fatalf("ParseCreationDate = %v, %v", got, ok)
	}
}