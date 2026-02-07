package storage

// Post — публикация.
type Post struct {
	ID        int    `json:"id"`
	Author    string `json:"author"`     // С большой буквы!
	Title     string `json:"title"`      // С большой буквы!
	Content   string `json:"content"`    // С большой буквы!
	CreatedAt int64  `json:"created_at"` // С большой буквы!
}

// Interface задаёт контракт на работу с БД.
type Interface interface {
	Posts() ([]Post, error)
	AddPost(Post) error
	UpdatePost(Post) error
	DeletePost(Post) error
}
