package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"keystore-manager/internal/manager"
	"keystore-manager/internal/store"
)

// App 是暴露给前端（Wails 绑定）的应用对象。
type App struct {
	ctx     context.Context
	mgr     *manager.Manager
	initErr error
}

// NewApp 创建应用实例并初始化数据目录与数据库。
func NewApp() *App {
	a := &App{}
	mgr, err := manager.New(resolveDataDir())
	if err != nil {
		a.initErr = err
		return a
	}
	a.mgr = mgr
	return a
}

// resolveDataDir 固定返回可执行文件所在目录下的 data 目录（<exe 目录>/data），
// 不允许通过环境变量或设置项修改，确保数据始终跟随软件本体存放。
func resolveDataDir() string {
	if exe, err := os.Executable(); err == nil {
		if exeDir := filepath.Dir(exe); exeDir != "" {
			return filepath.Join(exeDir, "data")
		}
	}
	return filepath.Join(".", "data")
}

func (a *App) ready() (*manager.Manager, error) {
	if a.initErr != nil {
		return nil, a.initErr
	}
	if a.mgr == nil {
		return nil, errors.New("应用尚未初始化")
	}
	return a.mgr, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	if a.mgr != nil {
		_ = a.mgr.Close()
	}
}

// GetOverview 返回首页概览：证书列表、统计、keytool 状态与数据目录。
func (a *App) GetOverview() (manager.Overview, error) {
	m, err := a.ready()
	if err != nil {
		return manager.Overview{}, err
	}
	return m.Overview()
}

// GenerateCertificate 生成新的签名证书，并在 data/<数据目录>/ 下写出 jks 与 keystore.properties。
func (a *App) GenerateCertificate(req manager.GenerateRequest) (store.Certificate, error) {
	m, err := a.ready()
	if err != nil {
		return store.Certificate{}, err
	}
	return m.Generate(req)
}

// ImportCertificate 导入已有密钥库文件到数据目录并登记。
func (a *App) ImportCertificate(req manager.ImportRequest) (store.Certificate, error) {
	m, err := a.ready()
	if err != nil {
		return store.Certificate{}, err
	}
	return m.Import(req)
}

// RefreshCertificate 重新调用 keytool 校验证书文件并刷新记录。
func (a *App) RefreshCertificate(id int64) (store.Certificate, error) {
	m, err := a.ready()
	if err != nil {
		return store.Certificate{}, err
	}
	return m.Refresh(id)
}

// RewriteProperties 重新生成 keystore.properties。
func (a *App) RewriteProperties(id int64) (store.Certificate, error) {
	m, err := a.ready()
	if err != nil {
		return store.Certificate{}, err
	}
	return m.RewriteProperties(id)
}

// DeleteCertificate 删除证书记录，可选是否同时删除磁盘文件。
func (a *App) DeleteCertificate(id int64, deleteFiles bool) error {
	m, err := a.ready()
	if err != nil {
		return err
	}
	return m.Delete(id, deleteFiles)
}

// OpenFolder 打开数据目录；projectKey 非空时打开对应的证书目录。
func (a *App) OpenFolder(projectKey string) error {
	m, err := a.ready()
	if err != nil {
		return err
	}
	return m.OpenFolder(projectKey)
}

// CopyText 写入系统剪贴板。
func (a *App) CopyText(text string) error {
	if a.ctx == nil {
		return errors.New("应用尚未启动")
	}
	return runtime.ClipboardSetText(a.ctx, text)
}

// PickKeystoreFile 弹出文件选择框，选择已有密钥库文件。
func (a *App) PickKeystoreFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用尚未启动")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择已有的密钥库文件（.jks / .keystore / .p12）",
		Filters: []runtime.FileFilter{
			{DisplayName: "密钥库文件 (*.jks; *.keystore; *.p12; *.pfx)", Pattern: "*.jks;*.keystore;*.p12;*.pfx"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
}

// PickKeytoolFile 弹出文件选择框，选择 keytool 可执行文件。
func (a *App) PickKeytoolFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用尚未启动")
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 keytool 可执行文件（位于 JDK 的 bin 目录）",
		Filters: []runtime.FileFilter{
			{DisplayName: "keytool (keytool.exe)", Pattern: "keytool.exe;keytool"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
}

// SaveKeytoolPath 保存自定义 keytool 路径；传空字符串恢复自动检测。返回最新概览。
func (a *App) SaveKeytoolPath(path string) (manager.Overview, error) {
	m, err := a.ready()
	if err != nil {
		return manager.Overview{}, err
	}
	if err := m.SetKeytoolPath(path); err != nil {
		return manager.Overview{}, err
	}
	return m.Overview()
}