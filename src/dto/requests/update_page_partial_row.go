package requests

import (
	"api-page/main/src/dto"
	"api-page/main/src/models"
	"time"

	"github.com/ArnoldPMolenaar/api-utils/utils"
)

type UpdatePagePartialRow struct {
	ID        *uint `json:"id"`
	PartialID uint  `json:"partialId" validate:"required"`
	// Use a pointer to uint for Position to allow zero value and required validation.
	Position  *uint   `json:"position" validate:"required"`
	NoGutters bool    `json:"noGutters"`
	Density   *string `json:"density" validate:"omitempty,max=32"`
	dto.RowGaps
	Hashtag         *string                      `json:"hashtag"`
	Align           *string                      `json:"align"`
	AlignXxl        *string                      `json:"alignXxl"`
	AlignXl         *string                      `json:"alignXl"`
	AlignLg         *string                      `json:"alignLg"`
	AlignMd         *string                      `json:"alignMd"`
	AlignSm         *string                      `json:"alignSm"`
	AlignContent    *string                      `json:"alignContent"`
	AlignContentXxl *string                      `json:"alignContentXxl"`
	AlignContentXl  *string                      `json:"alignContentXl"`
	AlignContentLg  *string                      `json:"alignContentLg"`
	AlignContentMd  *string                      `json:"alignContentMd"`
	AlignContentSm  *string                      `json:"alignContentSm"`
	Justify         *string                      `json:"justify"`
	JustifyXxl      *string                      `json:"justifyXxl"`
	JustifyXl       *string                      `json:"justifyXl"`
	JustifyLg       *string                      `json:"justifyLg"`
	JustifyMd       *string                      `json:"justifyMd"`
	JustifySm       *string                      `json:"justifySm"`
	UpdatedAt       *time.Time                   `json:"updatedAt"`
	Columns         []UpdatePagePartialRowColumn `json:"columns" validate:"required,min=1,dive"`
}

func (u *UpdatePagePartialRow) SetPagePartialRow(row *models.PagePartialRow, partialID uint) {
	columns := make([]UpdatePagePartialRowColumn, 0, len(row.Columns))
	for i := range row.Columns {
		column := UpdatePagePartialRowColumn{}
		column.SetPagePartialRowColumn(&row.Columns[i], partialID)
		columns = append(columns, column)
	}

	u.PartialID = partialID
	u.Position = &row.Position
	u.NoGutters = row.NoGutters
	u.Density = utils.PtrFromNullString(row.Density)
	u.SetRowGaps(row.RowGaps)
	u.Hashtag = utils.PtrFromNullString(row.Hashtag)
	u.Align = utils.PtrFromNullString(row.Align)
	u.AlignXxl = utils.PtrFromNullString(row.AlignXxl)
	u.AlignXl = utils.PtrFromNullString(row.AlignXl)
	u.AlignLg = utils.PtrFromNullString(row.AlignLg)
	u.AlignMd = utils.PtrFromNullString(row.AlignMd)
	u.AlignSm = utils.PtrFromNullString(row.AlignSm)
	u.AlignContent = utils.PtrFromNullString(row.AlignContent)
	u.AlignContentXxl = utils.PtrFromNullString(row.AlignContentXxl)
	u.AlignContentXl = utils.PtrFromNullString(row.AlignContentXl)
	u.AlignContentLg = utils.PtrFromNullString(row.AlignContentLg)
	u.AlignContentMd = utils.PtrFromNullString(row.AlignContentMd)
	u.AlignContentSm = utils.PtrFromNullString(row.AlignContentSm)
	u.Justify = utils.PtrFromNullString(row.Justify)
	u.JustifyXxl = utils.PtrFromNullString(row.JustifyXxl)
	u.JustifyXl = utils.PtrFromNullString(row.JustifyXl)
	u.JustifyLg = utils.PtrFromNullString(row.JustifyLg)
	u.JustifyMd = utils.PtrFromNullString(row.JustifyMd)
	u.JustifySm = utils.PtrFromNullString(row.JustifySm)
	u.Columns = columns
}
