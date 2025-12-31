package models

import (
	"database/sql/driver"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// 1. 定义时间格式常量 (Go 的时间格式化必须用这个具体的日子，不能改)
const TimeFormat = "2006-01-02 15:04:05"

// 2. 自定义 LocalTime 类型
type LocalTime time.Time

// MarshalJSON 实现 json.Marshaler 接口
// 当 JSON 序列化（返回给前端）时，会自动调用这个方法
func (t LocalTime) MarshalJSON() ([]byte, error) {
	// 格式化时间，并包裹在双引号中
	tTime := time.Time(t)
	// 如果是零值，返回 null
	if tTime.IsZero() {
		return []byte("null"), nil
	}
	// 格式化为 "2023-12-28 12:00:00"
	return []byte(fmt.Sprintf("\"%v\"", tTime.Format(TimeFormat))), nil
}

// Value 实现 driver.Valuer 接口
// 当 GORM 往数据库**存**数据时，调用这个方法
func (t LocalTime) Value() (driver.Value, error) {
	var zeroTime time.Time
	tTime := time.Time(t)
	if tTime.UnixNano() == zeroTime.UnixNano() {
		return nil, nil
	}
	return tTime, nil
}

// Scan 实现 sql.Scanner 接口
// 当 GORM 从数据库**读**数据时，调用这个方法
func (t *LocalTime) Scan(v interface{}) error {
	value, ok := v.(time.Time)
	if ok {
		*t = LocalTime(value)
		return nil
	}
	return fmt.Errorf("can not convert %v to timestamp", v)
}

// 3. 定义公共 BaseModel (替代 gorm.Model)
type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"` // 小写 id
	CreatedAt LocalTime      `json:"created_at"`           // 你的自定义时间类型
	UpdatedAt LocalTime      `json:"updated_at"`           // 你的自定义时间类型
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`       // 这里的 json:"-" 就像 Laravel 的 $hidden
}
