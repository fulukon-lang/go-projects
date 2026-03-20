package models

import (
	"log/slog"

	"github.com/boltdb/bolt"
)

// BBoltDBは、BoltDBのインスタンスを保持する構造体です。
type BBoltDB struct {
	// DBは、BoltDBのインスタンスを保持するフィールドです。
	DB *bolt.DB
}

// NewBBoltDBは、BoltDBのインスタンスを作成し、BBoltDB構造体を返す関数です。
func NewBBoltDB(path string) (*BBoltDB, error) {
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, err
	}
	return &BBoltDB{DB: db}, nil
}

// Closeは、BoltDBのインスタンスを閉じるメソッドです。
func (b *BBoltDB) Close() error {
	return b.DB.Close()
}

// BoltDBへの書き込みは、Updateメソッドを使用して行います。
func (b *BBoltDB) Write(bucketName string, key, value []byte) error {
	return b.DB.Update(func(tx *bolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists([]byte(bucketName))
		if err != nil {
			return err
		}
		slog.Info("DBへの書き込みに成功しました")
		return bucket.Put(key, value)
	})
}

// BoltDBからの読み込みは、Viewメソッドを使用して行います。
func (b *BBoltDB) Read(bucketName string, key []byte) ([]byte, error) {
	var value []byte
	err := b.DB.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(bucketName))
		if bucket == nil {
			return bolt.ErrBucketNotFound
		}
		slog.Info("DBからの読み込みに成功しました", "value", string(value))
		value = bucket.Get(key)
		return nil
	})
	return value, err
}
