package blog

import (
	"fmt"
	"time"

	"github.com/Abhishek48Shah/blog/internal/pagination"
	"github.com/Abhishek48Shah/blog/internal/util"
	"github.com/go-playground/validator/v10"
)

type Blog struct {
	Id        int        `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
type CreateBlogInput struct {
	Title   string
	Content string
}
type UpdateBlogInput struct {
	Title   *string
	Content *string
}
type BlogPage struct {
	Blogs      []Blog
	NextCursor *pagination.Cursor
}
type ListBlogsResponse struct {
	Blogs      []Blog `json:"blogs"`
	NextCursor string `json:"next_cursor,omitempty"`
}

func validateBlog(validate *validator.Validate, input any) error {
	if err := validate.Struct(input); err != nil {
		validationErr := make(map[string]string)
		for _, err := range err.(validator.ValidationErrors) {
			switch err.Field() {
			case "Title":
				switch err.Tag() {
				case "required":
				case "min":
					validationErr["title"] = "title must be 20 character long"
				case "max":
				}
			case "Content":
				switch err.Tag() {
				case "required":
				}
				validationErr[err.Field()] = fmt.Sprintf("")
			}
		}
		return util.ValidationErr(validationErr)
	}
	return nil
}
