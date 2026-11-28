package ply

import (
	"fmt"
	"strings"
)

var roleAliases = map[string]Role{
	"x": RoleX, "position_x": RoleX,
	"y": RoleY, "position_y": RoleY,
	"z": RoleZ, "position_z": RoleZ,
	"red": RoleRed, "r": RoleRed, "diffuse_red": RoleRed, "diffuse_r": RoleRed,
	"green": RoleGreen, "g": RoleGreen, "diffuse_green": RoleGreen, "diffuse_g": RoleGreen,
	"blue": RoleBlue, "b": RoleBlue, "diffuse_blue": RoleBlue, "diffuse_b": RoleBlue,
	"nx": RoleNormalX, "normal_x": RoleNormalX, "normalx": RoleNormalX,
	"ny": RoleNormalY, "normal_y": RoleNormalY, "normaly": RoleNormalY,
	"nz": RoleNormalZ, "normal_z": RoleNormalZ, "normalz": RoleNormalZ,
	"confidence": RoleConfidence, "conf": RoleConfidence,
	"weight": RoleConfidence, "quality": RoleConfidence,
}

func buildMapping(h Header, source string) (Mapping, error) {
	m := Mapping{
		Source:   source,
		Format:   h.Format.String(),
		Version:  h.Version,
		Roles:    make(map[string]*RoleMapping),
		Warnings: []string{},
	}
	roleOwner := make(map[Role]string)
	unknownVertexFields := 0

	for _, elem := range h.Elements {
		if strings.EqualFold(elem.Name, "vertex") {
			m.VertexCount = elem.Count
		}
		fixedOffset := int64(0)
		offsetKnown := h.Format != FormatASCII
		for i, prop := range elem.Properties {
			var offset *int64
			if offsetKnown {
				v := fixedOffset
				offset = &v
			}
			row := FieldMapping{
				Element:      elem.Name,
				Index:        i,
				Name:         prop.Name,
				Kind:         "scalar",
				Type:         string(prop.Type),
				BinaryOffset: offset,
				Action:       "skipped",
			}
			if prop.IsList {
				row.Kind = "list"
				row.CountType = string(prop.CountType)
				fixedOffset += int64(prop.CountType.Size())
				offsetKnown = false
			} else {
				row.BinarySize = prop.Type.Size()
				fixedOffset += int64(prop.Type.Size())
			}

			if strings.EqualFold(elem.Name, "vertex") {
				role := roleAliases[strings.ToLower(prop.Name)]
				if role != "" && !prop.IsList {
					if previous, exists := roleOwner[role]; exists {
						return Mapping{}, fmt.Errorf(
							"vertex properties %q and %q both map to role %s",
							previous, prop.Name, role,
						)
					}
					roleOwner[role] = prop.Name
					row.Role = string(role)
					row.Action = "mapped"
					m.Roles[string(role)] = &RoleMapping{
						Element:      elem.Name,
						Property:     prop.Name,
						Index:        i,
						Type:         string(prop.Type),
						BinaryOffset: offset,
						BinarySize:   prop.Type.Size(),
					}
				} else if role == "" {
					unknownVertexFields++
				}
			}
			m.Fields = append(m.Fields, row)
		}
	}

	if unknownVertexFields > 0 {
		m.Warnings = append(m.Warnings,
			fmt.Sprintf("%d unknown vertex properties will be parsed and skipped", unknownVertexFields))
	}
	addTripletWarning(&m, "color", RoleRed, RoleGreen, RoleBlue)
	addTripletWarning(&m, "normal", RoleNormalX, RoleNormalY, RoleNormalZ)
	return m, nil
}

func addTripletWarning(m *Mapping, name string, roles ...Role) {
	present := 0
	for _, role := range roles {
		if m.Roles[string(role)] != nil {
			present++
		}
	}
	if present > 0 && present < len(roles) {
		m.Warnings = append(m.Warnings,
			fmt.Sprintf("incomplete %s field group (%d of %d fields found)", name, present, len(roles)))
	}
}
