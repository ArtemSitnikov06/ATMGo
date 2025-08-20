package models

type User struct {
	Login     string `gorm:"primaryKey"`
	Name      string
	Age       int
	Gender    Gender
	HairColor HairColor
	Friends   []*User `gorm:"many2many:user_friends"`
}

type Gender string

const (
	Male   Gender = "Male"
	Female Gender = "Female"
)

type HairColor string

const (
	Blonde HairColor = "Blonde"
	Red              = "Red"
	Dark             = "Dark"
)
