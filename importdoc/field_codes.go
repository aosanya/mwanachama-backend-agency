package importdoc

import (
	"github.com/aosanya/mwanachama-backend-agency/models"
)

type FieldCode struct {
	Record string `json:"record"`
	Key    string `json:"key"`
	Prompt string `json:"prompt"`
	Code   string `json:"code"`
}

func (im *Importer) noteProposedFieldCodes(asked []models.StepQuestion, created models.Record) {
	for i, field := range created.Questions {
		if i < len(asked) && asked[i].Code == "" {
			im.result.FieldCodes = append(im.result.FieldCodes, FieldCode{
				Record: created.Code, Key: field.Key, Prompt: field.Prompt, Code: field.Code,
			})
		}
	}
}
