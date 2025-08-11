package comment

import "gorm.io/gorm"

type Repository interface {
	Create(*Comment) error
	FindByID(id uint) (*Comment, error)
	List() ([]Comment, error)
	Update(*Comment) error
	Delete(id uint) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &repository{db} }

func (r *repository) Create(c *Comment) error            { return r.db.Create(c).Error }
func (r *repository) FindByID(id uint) (*Comment, error) { var c Comment; err := r.db.First(&c, id).Error; return &c, err }
func (r *repository) List() ([]Comment, error)           { var xs []Comment; err := r.db.Find(&xs).Error; return xs, err }
func (r *repository) Update(c *Comment) error            { return r.db.Save(c).Error }
func (r *repository) Delete(id uint) error               { return r.db.Delete(&Comment{}, id).Error }
