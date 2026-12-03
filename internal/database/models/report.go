package models

import "time"

//nolint:tagliatelle // 字段命名与数据库列名保持一致
type Report struct {
	ID             int        `gorm:"primaryKey;autoIncrement" json:"id"`
	TimeArray      string     `gorm:"type:varchar(255);not null;default:'';comment:日期范围" json:"time_array"`
	Question       string     `gorm:"type:varchar(255);not null;comment:问题" json:"question"`
	LLMResult      string     `gorm:"type:text;comment:LLM返回的内容" json:"llm_result"`
	Content        string     `gorm:"type:text;comment:报告内容" json:"content"`
	Genre          int        `gorm:"type:smallint;not null;default:1;comment:报告类型 1:日报 2:周报 3:月报" json:"genre"`
	PodcastMP3URL  string     `gorm:"type:varchar(255);not null;default:'';comment:播客地址" json:"podcast_mp3_url"`
	PodcastContent string     `gorm:"type:text;comment:播客内容" json:"podcast_content"`
	CreatedAt      time.Time  `gorm:"type:timestamp;not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"type:timestamp;not null" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at,omitempty"`
}

func (Report) TableName() string {
	return "report"
}
