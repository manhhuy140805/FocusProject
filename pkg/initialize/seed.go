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

package initialize

import (
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
)

// Default credentials seeded on a fresh install (when the users table is empty).
// Change the password right after the first login.
const (
	DefaultAdminUsername = "admin"
	DefaultAdminEmail    = "admin@free-pi.local"
	DefaultAdminPassword = "123123123"
)

// SeedDefaultAdmin creates the initial admin account on a fresh install.
// It is a no-op when any user already exists. New users intentionally get no
// default project, so the admin starts with an empty workspace too.
func SeedDefaultAdmin() {
	s := db.NewSession()
	defer s.Close()

	count, err := s.Count(&user.User{})
	if err != nil {
		log.Errorf("Could not check for existing users to seed the default admin: %s", err)
		return
	}
	if count > 0 {
		return
	}

	newUser, err := models.RegisterUser(s, &user.User{
		Username: DefaultAdminUsername,
		Email:    DefaultAdminEmail,
		Password: DefaultAdminPassword,
	}, user.CreateUserOptions{SkipEmailConfirm: true})
	if err != nil {
		log.Errorf("Could not seed the default admin user: %s", err)
		return
	}

	newUser.IsAdmin = true
	if _, err := s.ID(newUser.ID).Cols("is_admin").Update(newUser); err != nil {
		log.Errorf("Could not grant admin rights to the seeded default admin: %s", err)
		return
	}

	if err := s.Commit(); err != nil {
		log.Errorf("Could not commit the seeded default admin: %s", err)
		return
	}

	log.Warningf("Seeded default admin account %q (%s) with the default password. Change it right after the first login!", DefaultAdminUsername, DefaultAdminEmail)
}
