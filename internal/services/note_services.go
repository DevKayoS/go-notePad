package services

type NoteServices struct{}

type CreateRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func NewNoteService() *NoteServices {
	return &NoteServices{}
}

func (ns *NoteServices) Create(body CreateRequest) {
}
