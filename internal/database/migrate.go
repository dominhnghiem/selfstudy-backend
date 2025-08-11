package database

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func migrations() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		{
			ID: "20250811_0001_users",
			Migrate: func(tx *gorm.DB) error {
				type User struct {
					ID    uint   `gorm:"primaryKey"`
					Name  string `gorm:"type:varchar(100);not null"`
					Email string `gorm:"type:varchar(100);unique;not null"`
				}
				return tx.AutoMigrate(&User{})
			},
			Rollback: func(tx *gorm.DB) error { return tx.Migrator().DropTable("users") },
		},
		{
			ID: "20250811_0002_categories",
			Migrate: func(tx *gorm.DB) error {
				type Category struct {
					ID   uint   `gorm:"primaryKey"`
					Name string `gorm:"type:varchar(100);not null"`
				}
				return tx.AutoMigrate(&Category{})
			},
			Rollback: func(tx *gorm.DB) error { return tx.Migrator().DropTable("categories") },
		},
		{
			ID: "20250811_0003_posts",
			Migrate: func(tx *gorm.DB) error {
				type Post struct {
					ID         uint   `gorm:"primaryKey"`
					Title      string `gorm:"type:varchar(200)"`
					Content    string
					UserID     uint
					CategoryID uint
				}
				return tx.AutoMigrate(&Post{})
			},
			Rollback: func(tx *gorm.DB) error { return tx.Migrator().DropTable("posts") },
		},
		{
			ID: "20250811_0004_comments",
			Migrate: func(tx *gorm.DB) error {
				type Comment struct {
					ID     uint `gorm:"primaryKey"`
					Text   string
					UserID uint
					PostID uint
				}
				return tx.AutoMigrate(&Comment{})
			},
			Rollback: func(tx *gorm.DB) error { return tx.Migrator().DropTable("comments") },
		},
	}
}

func RunMigrations(db *gorm.DB, direction string) error {
	m := gormigrate.New(db, gormigrate.DefaultOptions, migrations())
	if direction == "down" {
		return m.RollbackLast()
	}
	return m.Migrate()
}
