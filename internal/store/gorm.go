package store

import (
	"github.com/Lxrdjss/GoTP4/internal/contact"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type gormStore struct {
	db *gorm.DB
}

func NewGORMStore(dbPath string) (*gormStore, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&contact.Contact{}); err != nil {
		return nil, err
	}
	return &gormStore{db: db}, nil
}

func (s *gormStore) Add(c contact.Contact) (contact.Contact, error) {
	return c, s.db.Create(&c).Error
}
func (s *gormStore) List() ([]contact.Contact, error) {
	var out []contact.Contact
	return out, s.db.Order("id asc").Find(&out).Error
}
func (s *gormStore) Update(c contact.Contact) (contact.Contact, error) {
	return c, s.db.Save(&c).Error
}
func (s *gormStore) Delete(id uint) error {
	return s.db.Delete(&contact.Contact{}, id).Error
}
func (s *gormStore) GetByID(id uint) (contact.Contact, error) {
	var c contact.Contact
	return c, s.db.First(&c, id).Error
}
func (s *gormStore) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}