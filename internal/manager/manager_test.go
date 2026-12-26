package manager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"keystore-manager/internal/keytool"
	"keystore-manager/internal/store"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	if _, err := keytool.Locate(""); err != nil {
		t.Skipf("keytool 不可用，跳过集成测试：%v", err)
	}
	m, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

func TestBuildProperties(t *testing.T) {
	c := store.Certificate{
		FileStem:      "accountbook-release",
		StorePassword: "AbRelease-2026-Xxcbg",
		Alias:         "accountbook",
		KeyPassword:   "AbRelease-2026-Xxcbg",
	}
	got := BuildProperties(c)
	want := "storeFile=keystore/accountbook-release.jks\nstorePassword=AbRelease-2026-Xxcbg\nkeyAlias=accountbook\nkeyPassword=AbRelease-2026-Xxcbg\n"
	if got != want {
		t.Errorf("BuildProperties =\n%q\nwant\n%q", got, want)
	}
}

func TestGenerateInspectRewriteDelete(t *testing.T) {
	m := newTestManager(t)

	cert, err := m.Generate(GenerateRequest{
		Name:          "只为你记账",
		ProjectKey:    "youraccountbook",
		FileStem:      "accountbook-release",
		Alias:         "accountbook",
		StorePassword: "AbRelease-2026-Xxcbg",
		KeyPassword:   "AbRelease-2026-Xxcbg",
		KeyAlg:        "RSA",
		KeySize:       2048,
		ValidityDays:  10000,
		StoreType:     "PKCS12",
		DNameCN:       "XiaoXiao Software CangBaoGe",
		DNameO:        "XiaoXiao Software CangBaoGe",
		DNameC:        "CN",
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// 文件位置：data/<目录>/keystore/<文件>.jks 与 data/<目录>/keystore.properties
	jksPath := filepath.Join(m.DataDir(), "youraccountbook", "keystore", "accountbook-release.jks")
	propsPath := filepath.Join(m.DataDir(), "youraccountbook", "keystore.properties")
	if _, err := os.Stat(jksPath); err != nil {
		t.Fatalf("jks 文件未生成: %v", err)
	}
	props, err := os.ReadFile(propsPath)
	if err != nil {
		t.Fatalf("keystore.properties 未生成: %v", err)
	}
	wantProps := "storeFile=keystore/accountbook-release.jks\nstorePassword=AbRelease-2026-Xxcbg\nkeyAlias=accountbook\nkeyPassword=AbRelease-2026-Xxcbg\n"
	if string(props) != wantProps {
		t.Errorf("keystore.properties 内容不符:\n%s", props)
	}

	if cert.ID == 0 || cert.StoreFile != "youraccountbook/keystore/accountbook-release.jks" || cert.PropsFile != "youraccountbook/keystore.properties" {
		t.Errorf("记录路径字段不符: %+v", cert)
	}
	// SHA-256 指纹为 32 字节冒号分隔 => 95 个字符
	if len(cert.SHA256) != 95 {
		t.Errorf("SHA256 指纹长度异常: %q", cert.SHA256)
	}
	if cert.SHA1 == "" || cert.Serial == "" || cert.SigAlg == "" || cert.CertVersion != "3" {
		t.Errorf("证书解析信息不完整: %+v", cert)
	}
	if cert.Subject != "CN=XiaoXiao Software CangBaoGe, O=XiaoXiao Software CangBaoGe, C=CN" {
		t.Errorf("Subject = %q", cert.Subject)
	}
	if cert.Status != "valid" || !cert.FileExists || !cert.PropsExists || cert.DaysLeft < 9990 {
		t.Errorf("状态异常: status=%s file=%v props=%v days=%d", cert.Status, cert.FileExists, cert.PropsExists, cert.DaysLeft)
	}
	notAfter, err := time.Parse(time.RFC3339, cert.NotAfter)
	if err != nil {
		t.Fatalf("NotAfter 解析失败: %v (%q)", err, cert.NotAfter)
	}
	if d := time.Until(notAfter); d < 9000*24*time.Hour {
		t.Errorf("到期时间过近: %v", notAfter)
	}

	// 同一数据目录不能重复登记
	if _, err := m.Generate(GenerateRequest{
		Name: "重复", ProjectKey: "youraccountbook", FileStem: "dup-release", Alias: "dup",
		StorePassword: "123456", KeyPassword: "123456", DNameCN: "Dup",
	}); err == nil {
		t.Error("重复的数据目录应当报错")
	}

	// 删除 properties 后重写
	if err := os.Remove(propsPath); err != nil {
		t.Fatalf("remove props: %v", err)
	}
	rewritten, err := m.RewriteProperties(cert.ID)
	if err != nil {
		t.Fatalf("RewriteProperties: %v", err)
	}
	if !rewritten.PropsExists {
		t.Error("重写后 properties 应存在")
	}
	props2, _ := os.ReadFile(propsPath)
	if string(props2) != wantProps {
		t.Errorf("重写后的 properties 内容不符:\n%s", props2)
	}

	// 重新校验
	refreshed, err := m.Refresh(cert.ID)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if refreshed.SHA256 != cert.SHA256 || refreshed.Alias != "accountbook" {
		t.Errorf("Refresh 后信息不一致: %+v", refreshed)
	}

	// 概览统计
	ov, err := m.Overview()
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if ov.Stats.Total != 1 || ov.Stats.Valid != 1 || len(ov.Certificates) != 1 {
		t.Errorf("Overview 统计异常: %+v", ov.Stats)
	}
	if ov.KeytoolPath == "" || ov.KeytoolVersion == "" || ov.KeytoolError != "" {
		t.Errorf("keytool 状态异常: path=%q version=%q err=%q", ov.KeytoolPath, ov.KeytoolVersion, ov.KeytoolError)
	}

	// 删除记录与文件
	if err := m.Delete(cert.ID, true); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(jksPath); !os.IsNotExist(err) {
		t.Errorf("jks 文件应已删除: %v", err)
	}
	if _, err := os.Stat(propsPath); !os.IsNotExist(err) {
		t.Errorf("properties 文件应已删除: %v", err)
	}
	if _, err := os.Stat(filepath.Join(m.DataDir(), "youraccountbook")); !os.IsNotExist(err) {
		t.Errorf("空目录应已清理: %v", err)
	}
	ov2, err := m.Overview()
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if ov2.Stats.Total != 0 {
		t.Errorf("删除后总数应为 0，实际 %d", ov2.Stats.Total)
	}
}

func TestGenerateECDifferentKeyPasswordForJKS(t *testing.T) {
	m := newTestManager(t)

	// JKS 支持存储密码与密钥密码不同
	cert, err := m.Generate(GenerateRequest{
		Name: "EC 证书", ProjectKey: "ecapp", FileStem: "ecapp-release", Alias: "ecapp",
		StorePassword: "store123456", KeyPassword: "key654321",
		KeyAlg: "EC", KeySize: 256, ValidityDays: 3650, StoreType: "JKS",
		DNameCN: "EC Test", DNameC: "CN",
	})
	if err != nil {
		t.Fatalf("Generate JKS EC: %v", err)
	}
	if cert.StoreType != "JKS" || cert.KeyAlg != "EC" || cert.KeySize != 256 {
		t.Errorf("记录的算法/类型不符: %+v", cert)
	}
	if cert.KeyPassword != "key654321" || cert.StorePassword != "store123456" {
		t.Errorf("密码记录不符")
	}
	props, _ := os.ReadFile(filepath.Join(m.DataDir(), "ecapp", "keystore.properties"))
	if !strings.Contains(string(props), "keyPassword=key654321") {
		t.Errorf("properties 中应写入独立的 keyPassword:\n%s", props)
	}

	// PKCS12 两个密码不同应被拒绝
	if _, err := m.Generate(GenerateRequest{
		Name: "坏证书", ProjectKey: "badapp", FileStem: "badapp-release", Alias: "badapp",
		StorePassword: "store123456", KeyPassword: "key654321",
		KeyAlg: "RSA", KeySize: 2048, ValidityDays: 3650, StoreType: "PKCS12",
		DNameCN: "Bad",
	}); err == nil {
		t.Error("PKCS12 密码不一致应当报错")
	}
}

func TestValidation(t *testing.T) {
	m := newTestManager(t)

	base := GenerateRequest{
		Name: "测试", ProjectKey: "app1", FileStem: "app1-release", Alias: "app1",
		StorePassword: "Passw0rd-x", KeyPassword: "Passw0rd-x",
		KeyAlg: "RSA", KeySize: 2048, ValidityDays: 3650, StoreType: "PKCS12",
		DNameCN: "Test App",
	}

	bad := []struct {
		name   string
		mutate func(r *GenerateRequest)
	}{
		{"空名称", func(r *GenerateRequest) { r.Name = "" }},
		{"非法目录名", func(r *GenerateRequest) { r.ProjectKey = "../evil" }},
		{"非法文件名", func(r *GenerateRequest) { r.FileStem = "a/b" }},
		{"非法别名", func(r *GenerateRequest) { r.Alias = "a b" }},
		{"短密码", func(r *GenerateRequest) { r.StorePassword = "123" }},
		{"密码含等号", func(r *GenerateRequest) { r.StorePassword = "abc=def"; r.KeyPassword = "abc=def" }},
		{"缺 CN", func(r *GenerateRequest) { r.DNameCN = "" }},
		{"CN 含逗号", func(r *GenerateRequest) { r.DNameCN = "a,b" }},
		{"RSA 长度非法", func(r *GenerateRequest) { r.KeySize = 1024 }},
		{"有效期非法", func(r *GenerateRequest) { r.ValidityDays = 40000 }},
		{"类型非法", func(r *GenerateRequest) { r.StoreType = "BKS" }},
	}
	for _, tc := range bad {
		r := base
		tc.mutate(&r)
		if _, err := m.Generate(r); err == nil {
			t.Errorf("%s：应当校验失败", tc.name)
		}
	}

	// 目录已存在且非空
	projDir := filepath.Join(m.DataDir(), "occupied")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := base
	r.ProjectKey = "occupied"
	if _, err := m.Generate(r); err == nil {
		t.Error("目录非空应当校验失败")
	}
}

func TestImportAndDeleteKeepFiles(t *testing.T) {
	m := newTestManager(t)

	// 先用 Generate 造一个真实密钥库，再把它当作“已有证书”从外部导入
	tmp := t.TempDir()
	srcDir := filepath.Join(tmp, "legacy")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	srcPath := filepath.Join(srcDir, "ofy-release.jks")
	kt, err := keytool.Locate("")
	if err != nil {
		t.Skipf("keytool 不可用：%v", err)
	}
	if err := keytool.Generate(kt, keytool.GenerateOptions{
		KeystorePath: srcPath, StoreType: "PKCS12", StorePassword: "Ofy-FDb49DQwLhjuzfGK629P",
		Alias: "ofy", KeyAlg: "RSA", KeySize: 2048, ValidityDays: 10000,
		DNAME: "CN=yourfilesystem, O=yourfilesystem, C=CN",
	}); err != nil {
		t.Fatalf("准备源密钥库失败: %v", err)
	}

	cert, err := m.Import(ImportRequest{
		SourcePath:    srcPath,
		Name:          "文件系统",
		ProjectKey:    "yourfilesystem",
		StorePassword: "Ofy-FDb49DQwLhjuzfGK629P",
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if cert.Alias != "ofy" || cert.KeyAlg != "RSA" || cert.KeySize != 2048 || cert.StoreType != "PKCS12" {
		t.Errorf("导入解析信息不符: %+v", cert)
	}
	if cert.DNameCN != "yourfilesystem" || cert.DNameC != "CN" {
		t.Errorf("导入 DN 解析不符: CN=%q C=%q", cert.DNameCN, cert.DNameC)
	}
	if cert.ValidityDays != 10000 {
		t.Errorf("导入有效期应为 10000 天，实际 %d", cert.ValidityDays)
	}
	dest := filepath.Join(m.DataDir(), "yourfilesystem", "keystore", "ofy-release.jks")
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("目标 jks 不存在: %v", err)
	}
	// 源文件保留
	if _, err := os.Stat(srcPath); err != nil {
		t.Errorf("源文件不应被删除: %v", err)
	}
	props, _ := os.ReadFile(filepath.Join(m.DataDir(), "yourfilesystem", "keystore.properties"))
	want := "storeFile=keystore/ofy-release.jks\nstorePassword=Ofy-FDb49DQwLhjuzfGK629P\nkeyAlias=ofy\nkeyPassword=Ofy-FDb49DQwLhjuzfGK629P\n"
	if string(props) != want {
		t.Errorf("导入后 properties 不符:\n%s", props)
	}

	// 错误密码
	if _, err := m.Import(ImportRequest{SourcePath: srcPath, ProjectKey: "wrongpass", StorePassword: "wrong-password"}); err == nil {
		t.Error("错误密码应当导入失败")
	}

	// 仅删除记录，保留文件
	if err := m.Delete(cert.ID, false); err != nil {
		t.Fatalf("Delete(false): %v", err)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Errorf("deleteFiles=false 时不应删除文件: %v", err)
	}
}

func TestDeriveProjectKey(t *testing.T) {
	cases := map[string]string{
		"accountbook-release": "accountbook",
		"ofy-release":         "ofy",
		"My App.Sign":         "my-app-sign",
		"---":                 "",
		"2026-release":        "2026",
	}
	for in, want := range cases {
		if got := deriveProjectKey(in); got != want {
			t.Errorf("deriveProjectKey(%q) = %q, want %q", in, got, want)
		}
	}
}