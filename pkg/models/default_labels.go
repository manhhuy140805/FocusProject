// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"strings"

	"xorm.io/xorm"
)

type defaultProjectLabel struct {
	title    string
	hexColor string
}

// Labels every project starts with (per project owner) when they do not exist yet.
var defaultProjectLabels = []defaultProjectLabel{
	{title: "BUG", hexColor: "d41629"},
	{title: "EPIC", hexColor: "7f23ff"},
	{title: "FEATURE", hexColor: "0f50b8"},
	{title: "MILESTONE", hexColor: "e69f00"},
	{title: "TASK", hexColor: "00664b"},
}

// ensureDefaultProjectLabels makes sure the project owner has the default ticket
// labels. Existing labels with the same title (case-insensitive) are kept as-is.
func ensureDefaultProjectLabels(s *xorm.Session, ownerID int64) error {
	if ownerID <= 0 {
		return nil
	}
	for _, def := range defaultProjectLabels {
		exists, err := s.Where("created_by_id = ? AND LOWER(title) = ?", ownerID, strings.ToLower(def.title)).
			Exist(&Label{})
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		label := &Label{
			Title:       def.title,
			HexColor:    def.hexColor,
			CreatedByID: ownerID,
		}
		if _, err := s.Insert(label); err != nil {
			return err
		}
	}
	return nil
}
