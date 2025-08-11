package user

import "gorm.io/gorm"

type Repository interface {
	Create(*User) error
	FindByID(id uint) (*User, error)
	List() ([]User, error)
	Update(*User) error
	Delete(id uint) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db} }

func (r *repository) Create(u *User) error            { return r.db.Create(u).Error }
func (r *repository) FindByID(id uint) (*User, error) { var u User; err := r.db.First(&u, id).Error; return &u, err }
func (r *repository) List() ([]User, error)           { var xs []User; err := r.db.Find(&xs).Error; return xs, err }
func (r *repository) Update(u *User) error            { return r.db.Save(u).Error }
func (r *repository) Delete(id uint) error            { return r.db.Delete(&User{}, id).Error }
