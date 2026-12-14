package importdoc

import ()

func (in Request) controls() []Control {
	out := append([]Control(nil), in.Controls...)
	for _, statements := range [][]Statement{in.Values, in.Rules} {
		for _, st := range statements {
			out = append(out, Control{ID: st.ID, Code: st.Code, Text: st.Text})
		}
	}
	return out
}

func (in Request) controlAttachments() []Attachment {
	out := append([]Attachment(nil), in.ControlAttachments...)
	for _, legacy := range [][]Attachment{in.ValueAttachments, in.RuleAttachments} {
		for _, a := range legacy {
			a.ControlCode = FirstNonEmpty(a.ControlCode, a.ValueCode, a.RuleCode)
			a.ControlID = FirstNonEmpty(a.ControlID, a.ValueID, a.RuleID)
			out = append(out, a)
		}
	}
	return out
}
