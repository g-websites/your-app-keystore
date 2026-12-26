package manager

import (
	"fmt"
	"os"

	"keystore-manager/internal/store"
)

// BuildProperties 生成 Android 工程可直接读取的 keystore.properties 内容。
// storeFile 为相对工程根目录（即 properties 文件所在目录）的路径，统一使用 / 分隔。
//
//	storeFile=keystore/accountbook-release.jks
//	storePassword=******
//	keyAlias=accountbook
//	keyPassword=******
func BuildProperties(c store.Certificate) string {
	return fmt.Sprintf("storeFile=keystore/%s.jks\nstorePassword=%s\nkeyAlias=%s\nkeyPassword=%s\n",
		c.FileStem, c.StorePassword, c.Alias, c.KeyPassword)
}

// writePropertiesFile 将 properties 内容写入磁盘（UTF-8 无 BOM，LF 换行）。
func writePropertiesFile(path string, c store.Certificate) error {
	if err := os.WriteFile(path, []byte(BuildProperties(c)), 0o644); err != nil {
		return fmt.Errorf("写入 keystore.properties 失败：%w", err)
	}
	return nil
}