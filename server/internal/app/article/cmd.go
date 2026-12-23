package article

import "time"

// CreateArticleCmd 创建文章命令。
type CreateArticleCmd struct {
	Title         string
	Summary       string
	AISummary     *string
	LeadIn        *string
	Content       string
	Cover         *string
	ShowCover     *bool
	ShowCoverHero *bool
	CategoryID    *int64
	TagIDs        []int64
	ShortURL      *string
	IsPublished   bool
	IsTop         bool
	AllowComment  *bool
	IsOriginal    bool
	ExtInfo       []byte
	Presentation  []byte
	CreatedAt     *time.Time // 可选：因为可能会有自定义发布时间的需求
	Views         *int64     // 可选：迁移时可指定初始阅读量
}

// UpdateArticleCmd 更新文章命令。
type UpdateArticleCmd struct {
	ID                 int64
	Title              string
	Summary            string
	AISummary          *string
	LeadIn             *string
	Content            string
	Cover              *string
	ShowCover          *bool
	ShowCoverHero      *bool
	CategoryID         *int64
	TagIDs             []int64
	ShortURL           string
	IsPublished        bool
	IsTop              bool
	AllowComment       *bool
	IsOriginal         bool
	ExtInfo            []byte
	Presentation       []byte
	UpdatePresentation bool
	Views              *int64 // 可选：直接设置文章累计阅读量
	Likes              *int64 // 可选：直接设置文章累计喜欢数
}

// ResetFederationSignalsCmd 重置文章联合条目状态命令。
type ResetFederationSignalsCmd struct {
	ID        int64
	Mentions  []string
	Citations []string
	Retrigger bool
}

// BatchSetPublishedCmd 批量设置文章发布状态命令。
type BatchSetPublishedCmd struct {
	IDs         []int64
	IsPublished bool
}

// BatchSetTopCmd 批量设置文章置顶状态命令。
type BatchSetTopCmd struct {
	IDs   []int64
	IsTop bool
}

// BatchUpdateCmd 批量修改文章分类、标签及展示属性。
// 指针字段为 nil 表示不修改；TagMode 为空表示不修改标签。
type BatchUpdateCmd struct {
	IDs           []int64
	CategoryID    *int64
	ClearCategory bool
	TagIDs        []int64
	TagMode       string // append / replace / clear
	IsPublished   *bool
	IsTop         *bool
	IsOriginal    *bool
	ShowCover     *bool
	ShowCoverHero *bool
}

// BatchDeleteCmd 批量删除文章命令。
type BatchDeleteCmd struct {
	IDs []int64
}
