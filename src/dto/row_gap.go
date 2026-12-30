package dto

import "api-page/main/src/models"

type RowGap struct {
	Row    *float64 `json:"row" validate:"required,gte=0"`
	Column *float64 `json:"column" validate:"required,gte=0"`
}

type RowGaps struct {
	Gap    *RowGap `json:"gap"`
	GapXxl *RowGap `json:"gapXxl"`
	GapXl  *RowGap `json:"gapXl"`
	GapLg  *RowGap `json:"gapLg"`
	GapMd  *RowGap `json:"gapMd"`
	GapSm  *RowGap `json:"gapSm"`
}

func (g *RowGaps) SetRowGaps(gaps models.RowGaps) {
	g.Gap = rowGapFromModel(gaps.Gap)
	g.GapXxl = rowGapFromModel(gaps.GapXxl)
	g.GapXl = rowGapFromModel(gaps.GapXl)
	g.GapLg = rowGapFromModel(gaps.GapLg)
	g.GapMd = rowGapFromModel(gaps.GapMd)
	g.GapSm = rowGapFromModel(gaps.GapSm)
}

func rowGapFromModel(gap models.RowGap) *RowGap {
	if gap == nil {
		return nil
	}
	return &RowGap{Row: gap["row"], Column: gap["column"]}
}

func (g RowGaps) ToModel() models.RowGaps {
	return models.RowGaps{
		Gap:    g.Gap.toModel(),
		GapXxl: g.GapXxl.toModel(),
		GapXl:  g.GapXl.toModel(),
		GapLg:  g.GapLg.toModel(),
		GapMd:  g.GapMd.toModel(),
		GapSm:  g.GapSm.toModel(),
	}
}

func (g *RowGap) toModel() models.RowGap {
	if g == nil {
		return nil
	}
	return models.RowGap{"row": g.Row, "column": g.Column}
}
