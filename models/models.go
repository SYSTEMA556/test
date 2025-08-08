// models/models.go
package models

import "gorm.io/gorm"

type User struct {
  gorm.Model
  Name string `gorm:"not null"`
}

type Novel struct {
  gorm.Model
  Title  string
  UserID uint
  User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

type Tag struct {
  gorm.Model
  Name string `gorm:"uniqueIndex"`
}
