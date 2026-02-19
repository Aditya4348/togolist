

package types

import "time"

type Todo struct {
    ID          int       `gorm:"primaryKey" json:"id"`
    Title       string    `gorm:"column:task_name" json:"task_name"`
    Description string    `gorm:"column:task_desk" json:"task_desk"`
    Date        time.Time `json:"date"`
    IsCompleted bool      `gorm:"column:is_completed" json:"is_completed"`
}

