// Package store 负责 SQLite 持久化：证书记录（certificates）与设置（settings）。
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 纯 Go SQLite 驱动，无需 CGO
)

// ErrNotFound 表示记录不存在。
var ErrNotFound = errors.New("记录不存在")

// Certificate 是一条签名证书记录。StoreFile / PropsFile 为相对数据目录的路径（以 / 分隔）。
type Certificate struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	ProjectKey    string `json:"projectKey"`
	FileStem      string `json:"fileStem"`
	StoreFile     string `json:"storeFile"`
	PropsFile     string `json:"propsFile"`
	Alias         string `json:"alias"`
	StorePassword string `json:"storePassword"`
	KeyPassword   string `json:"keyPassword"`
	KeyAlg        string `json:"keyAlg"`
	KeySize       int    `json:"keySize"`
	ValidityDays  int    `json:"validityDays"`
	DNameCN       string `json:"dnameCN"`
	DNameOU       string `json:"dnameOU"`
	DNameO        string `json:"dnameO"`
	DNameL        string `json:"dnameL"`
	DNameST       string `json:"dnameST"`
	DNameC        string `json:"dnameC"`
	StoreType     string `json:"storeType"`
	Serial        string `json:"serial"`
	SHA1          string `json:"sha1"`
	SHA256        string `json:"sha256"`
	SigAlg        string `json:"sigAlg"`
	KeyDesc       string `json:"keyDesc"`
	CertVersion   string `json:"certVersion"`
	Subject       string `json:"subject"`
	Issuer        string `json:"issuer"`
	NotBefore     string `json:"notBefore"`
	NotAfter      string `json:"notAfter"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`

	// 以下字段不落库，由 manager 在读取时实时计算后填充给前端。
	Status            string `json:"status"` // valid | expiring | expired | missing
	DaysLeft          int    `json:"daysLeft"`
	FileExists        bool   `json:"fileExists"`
	PropsExists       bool   `json:"propsExists"`
	AbsPath           string `json:"absPath"`
	PropsAbsPath      string `json:"propsAbsPath"`
	PropertiesContent string `json:"propertiesContent"`
}

// Store 封装数据库连接。
type Store struct {
	db   *sql.DB
	path string
}

const schemaCertificates = `
CREATE TABLE IF NOT EXISTS certificates (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  project_key TEXT NOT NULL UNIQUE,
  file_stem TEXT NOT NULL,
  store_file TEXT NOT NULL,
  props_file TEXT NOT NULL,
  alias TEXT NOT NULL,
  store_password TEXT NOT NULL,
  key_password TEXT NOT NULL,
  key_alg TEXT NOT NULL,
  key_size INTEGER NOT NULL DEFAULT 0,
  validity_days INTEGER NOT NULL DEFAULT 0,
  dname_cn TEXT NOT NULL DEFAULT '',
  dname_ou TEXT NOT NULL DEFAULT '',
  dname_o TEXT NOT NULL DEFAULT '',
  dname_l TEXT NOT NULL DEFAULT '',
  dname_st TEXT NOT NULL DEFAULT '',
  dname_c TEXT NOT NULL DEFAULT '',
  store_type TEXT NOT NULL DEFAULT 'PKCS12',
  serial TEXT NOT NULL DEFAULT '',
  sha1 TEXT NOT NULL DEFAULT '',
  sha256 TEXT NOT NULL DEFAULT '',
  sig_alg TEXT NOT NULL DEFAULT '',
  key_desc TEXT NOT NULL DEFAULT '',
  cert_version TEXT NOT NULL DEFAULT '',
  subject TEXT NOT NULL DEFAULT '',
  issuer TEXT NOT NULL DEFAULT '',
  not_before TEXT NOT NULL DEFAULT '',
  not_after TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
`

const schemaSettings = `
CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
`

// Open 打开（或创建）数据库并初始化表结构。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// SQLite 单连接串行访问即可，避免并发写锁冲突。
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	for _, stmt := range []string{schemaCertificates, schemaSettings} {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("初始化数据表失败：%w", err)
		}
	}
	return nil
}

// Close 关闭数据库连接。
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path 返回数据库文件路径。
func (s *Store) Path() string { return s.path }

const certColumns = `id, name, project_key, file_stem, store_file, props_file, alias,
store_password, key_password, key_alg, key_size, validity_days,
dname_cn, dname_ou, dname_o, dname_l, dname_st, dname_c,
store_type, serial, sha1, sha256, sig_alg, key_desc, cert_version,
subject, issuer, not_before, not_after, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCertificate(sc rowScanner) (*Certificate, error) {
	c := &Certificate{}
	err := sc.Scan(
		&c.ID, &c.Name, &c.ProjectKey, &c.FileStem, &c.StoreFile, &c.PropsFile, &c.Alias,
		&c.StorePassword, &c.KeyPassword, &c.KeyAlg, &c.KeySize, &c.ValidityDays,
		&c.DNameCN, &c.DNameOU, &c.DNameO, &c.DNameL, &c.DNameST, &c.DNameC,
		&c.StoreType, &c.Serial, &c.SHA1, &c.SHA256, &c.SigAlg, &c.KeyDesc, &c.CertVersion,
		&c.Subject, &c.Issuer, &c.NotBefore, &c.NotAfter, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Insert 新增证书记录，回填 ID。
func (s *Store) Insert(c *Certificate) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO certificates (
		name, project_key, file_stem, store_file, props_file, alias,
		store_password, key_password, key_alg, key_size, validity_days,
		dname_cn, dname_ou, dname_o, dname_l, dname_st, dname_c,
		store_type, serial, sha1, sha256, sig_alg, key_desc, cert_version,
		subject, issuer, not_before, not_after, created_at, updated_at
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.Name, c.ProjectKey, c.FileStem, c.StoreFile, c.PropsFile, c.Alias,
		c.StorePassword, c.KeyPassword, c.KeyAlg, c.KeySize, c.ValidityDays,
		c.DNameCN, c.DNameOU, c.DNameO, c.DNameL, c.DNameST, c.DNameC,
		c.StoreType, c.Serial, c.SHA1, c.SHA256, c.SigAlg, c.KeyDesc, c.CertVersion,
		c.Subject, c.Issuer, c.NotBefore, c.NotAfter, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		if isUniqueErr(err) {
			return 0, fmt.Errorf("数据目录 %q 已被占用，请更换后重试", c.ProjectKey)
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	c.ID = id
	return id, nil
}

// Update 更新证书的信息字段（不含路径、密码等创建时确定的字段）。
func (s *Store) Update(c *Certificate) error {
	_, err := s.db.Exec(`UPDATE certificates SET
		name = ?, store_type = ?, serial = ?, sha1 = ?, sha256 = ?, sig_alg = ?, key_desc = ?,
		cert_version = ?, subject = ?, issuer = ?, not_before = ?, not_after = ?,
		key_alg = ?, key_size = ?, validity_days = ?, updated_at = ?
		WHERE id = ?`,
		c.Name, c.StoreType, c.Serial, c.SHA1, c.SHA256, c.SigAlg, c.KeyDesc,
		c.CertVersion, c.Subject, c.Issuer, c.NotBefore, c.NotAfter,
		c.KeyAlg, c.KeySize, c.ValidityDays, c.UpdatedAt, c.ID,
	)
	return err
}

// Delete 删除证书记录。
func (s *Store) Delete(id int64) error {
	res, err := s.db.Exec(`DELETE FROM certificates WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Get 按 ID 获取证书。
func (s *Store) Get(id int64) (*Certificate, error) {
	row := s.db.QueryRow(`SELECT `+certColumns+` FROM certificates WHERE id = ?`, id)
	c, err := scanCertificate(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

// GetByProjectKey 按数据子目录名获取证书，不存在时返回 (nil, nil)。
func (s *Store) GetByProjectKey(key string) (*Certificate, error) {
	row := s.db.QueryRow(`SELECT `+certColumns+` FROM certificates WHERE project_key = ?`, key)
	c, err := scanCertificate(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return c, err
}

// List 返回全部证书记录，按创建时间倒序（最新在前）。
func (s *Store) List() ([]Certificate, error) {
	rows, err := s.db.Query(`SELECT ` + certColumns + ` FROM certificates ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Certificate, 0)
	for rows.Next() {
		c, err := scanCertificate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// GetSetting 读取设置项，不存在时返回空字符串。
func (s *Store) GetSetting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// SetSetting 写入（或更新）设置项。
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// NowRFC3339 返回当前本地时间的 RFC3339 字符串。
func NowRFC3339(t time.Time) string {
	return t.Local().Format(time.RFC3339)
}