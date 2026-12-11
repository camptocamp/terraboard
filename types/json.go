package types

import (
	"encoding/json"
	"fmt"
)

/*********************************************
 * Json object types allowing to define custom unmarshalling
 * rules while maintaining compatibility with Gorm
 *********************************************/

type planOutputList []PlanOutput
type planVariableList []PlanModelVariable
type planStateOutputList []PlanStateOutput
type planStateResourceAttributeList []PlanStateResourceAttribute
type rawJSON string

func (p *planOutputList) UnmarshalJSON(b []byte) error {
	tmp := map[string]Change{}
	err := json.Unmarshal(b, &tmp)
	if err != nil {
		return err
	}

	var list planOutputList
	for key, value := range tmp {
		output := PlanOutput{
			Name:   key,
			Change: value,
		}
		list = append(list, output)
	}

	*p = list
	return nil
}

func (p *planVariableList) UnmarshalJSON(b []byte) error {
	var tmp map[string]interface{}
	err := json.Unmarshal(b, &tmp)
	if err != nil {
		return err
	}

	var list planVariableList
	for key, value := range tmp {
		list = append(list, PlanModelVariable{
			Key:   key,
			Value: fmt.Sprintf("%v", value),
		})
	}

	*p = list
	return nil
}

func (p *planStateOutputList) UnmarshalJSON(b []byte) error {
	var tmp map[string]struct {
		PlanStateOutput
		Value json.RawMessage `json:"value"`
	}
	err := json.Unmarshal(b, &tmp)
	if err != nil {
		return err
	}

	var list planStateOutputList
	for key, value := range tmp {
		output := value.PlanStateOutput
		output.Name = key
		if raw := string(value.Value); raw != "" && raw != "null" {
			output.Value = raw
			if raw[0] == '"' {
				if err := json.Unmarshal(value.Value, &output.Value); err != nil {
					return err
				}
			}
		}
		list = append(list, output)
	}

	*p = list
	return nil
}

func (p *planStateResourceAttributeList) UnmarshalJSON(b []byte) error {
	var tmp map[string]interface{}
	err := json.Unmarshal(b, &tmp)
	if err != nil {
		return err
	}

	var list planStateResourceAttributeList
	for key, value := range tmp {
		list = append(list, PlanStateResourceAttribute{
			Key:   key,
			Value: fmt.Sprintf("%v", value),
		})
	}

	*p = list
	return nil
}

func (p *rawJSON) UnmarshalJSON(b []byte) error {
	*p = rawJSON(string(b))
	return nil
}
