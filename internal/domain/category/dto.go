package category

type CreateReq struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}
type UpdateReq struct {
	Name string `json:"name" validate:"omitempty,min=2,max=100"`
}

type CategoryRes struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

func toRes(c *Category) CategoryRes { return CategoryRes{ID: c.ID, Name: c.Name} }
