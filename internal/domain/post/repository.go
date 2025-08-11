package post

import "gorm.io/gorm"

type Repository interface {
	Create(*Post) error
	FindByID(id uint) (*Post, error)
	List() ([]Post, error)
	Update(*Post) error
	Delete(id uint) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db} }

func (r *repository) Create(p *Post) error            { return r.db.Create(p).Error }
func (r *repository) FindByID(id uint) (*Post, error) { var p Post; err := r.db.First(&p, id).Error; return &p, err }
func (r *repository) List() ([]Post, error)           { var xs []Post; err := r.db.Find(&xs).Error; return xs, err }
func (r *repository) Update(p *Post) error            { return r.db.Save(p).Error }
func (r *repository) Delete(id uint) error            { return r.db.Delete(&Post{}, id).Error }
