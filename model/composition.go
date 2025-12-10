package model

type Composition struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	UserID    uint   `json:"user_id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type CompositionRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	UserID  uint   `json:"user_id" binding:"required"`
}
type CompositionResponse struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	UserID  uint   `json:"user_id"`
}
type CompositionListResponse struct {
	Compositions []CompositionResponse `json:"compositions"`
}
type CompositionModifyRequest struct {
	ID      uint   `json:"id" binding:"required"`
	Title   string `json:"title"`
	Content string `json:"content"`
	UserID  uint   `json:"user_id" binding:"required"`
}
type CompositionDeleteRequest struct {
	ID     uint `json:"id" binding:"required"`
	UserID uint `json:"user_id" binding:"required"`
}
type CompositionGetRequest struct {
	ID     uint `json:"id" binding:"required"`
	UserID uint `json:"user_id" binding:"required"`
}
type CompositionListRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}
type CompositionGenerateRequest struct {
	Prompt       string `json:"prompt" binding:"required"`
	Requirements string `json:"requirements" binding:"required"`
	UserID       uint   `json:"user_id" binding:"required"`
}
type CompositionGenerateResponse struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
type CompositionEvaluateRequest struct {
	Essay  string `json:"essay" binding:"required"`
	UserID uint   `json:"user_id" binding:"required"`
}
type CompositionEvaluateResponse struct {
	Feedback string `json:"feedback"`
}
type CompositionModifyContentRequest struct {
	Essay    string `json:"essay" binding:"required"`
	Feedback string `json:"feedback" binding:"required"`
	UserID   uint   `json:"user_id" binding:"required"`
}
type CompositionModifyContentResponse struct {
	ModifiedEssay string `json:"modified_essay"`
}

type CompositionOutlineRequest struct {
	Essay  string `json:"essay" binding:"required"`
	UserID uint   `json:"user_id" binding:"required"`
}

type CompositionOutlineResponse struct {
	Outline string `json:"outline"`
}
