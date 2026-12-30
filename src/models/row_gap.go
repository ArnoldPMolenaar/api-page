package models

type RowGap map[string]*float64

type RowGaps struct {
	Gap    RowGap `gorm:"type:jsonb;serializer:json"`
	GapXxl RowGap `gorm:"type:jsonb;serializer:json"`
	GapXl  RowGap `gorm:"type:jsonb;serializer:json"`
	GapLg  RowGap `gorm:"type:jsonb;serializer:json"`
	GapMd  RowGap `gorm:"type:jsonb;serializer:json"`
	GapSm  RowGap `gorm:"type:jsonb;serializer:json"`
}
