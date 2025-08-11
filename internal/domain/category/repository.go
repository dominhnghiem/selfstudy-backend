package category

import "gorm.io/gorm"

type Repository interface {
	Create(*Category) error
	FindByID(id uint) (*Category, error)
	List() ([]Category, error)
	Update(*Category) error
	Delete(id uint) error
}

type repository struct{ db *gorm.DB }
func NewRepository(db *gorm.DB) Repository { return &repository{db} }

func (r *repository) Create(c *Category) error              { return r.db.Create(c).Error }
func (r *repository) FindByID(id uint) (*Category, error)   { var c Category; err := r.db.First(&c, id).Error; return &c, err }
func (r *repository) List() ([]Category, error)             { var xs []Category; err := r.db.Find(&xs).Error; return xs, err }
func (r *repository) Update(c *Category) error              { return r.db.Save(c).Error }
func (r *repository) Delete(id uint) error                  { return r.db.Delete(&Category{}, id).Error }
