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

package mail

import (
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/version"
	"github.com/stretchr/testify/assert"
	"github.com/wneessen/go-mail"
)

func TestGetMessageUsesFocusProjectBranding(t *testing.T) {
	config.ServicePublicURL.Set("https://tickets.example.com/")
	config.MailerFromEmail.Set("test@example.com")

	opts := &Opts{
		To:          "recipient@example.com",
		Subject:     "Test",
		Message:     "Hello",
		ContentType: ContentTypePlain,
	}

	m := getMessage(opts)

	from := m.GetFromString()
	assert.Len(t, from, 1)
	assert.Contains(t, from[0], "FocusProject")
	assert.Contains(t, from[0], "test@example.com")
	assert.Equal(t, []string{"FocusProject " + version.Version}, m.GetGenHeader(mail.HeaderUserAgent))
}

func TestGetMessageKeepsExplicitFrom(t *testing.T) {
	config.ServicePublicURL.Set("https://tickets.example.com/")
	config.MailerFromEmail.Set("test@example.com")

	opts := &Opts{
		From:        "Custom Sender <custom@example.com>",
		To:          "recipient@example.com",
		Subject:     "Test",
		Message:     "Hello",
		ContentType: ContentTypePlain,
	}

	m := getMessage(opts)

	from := m.GetFromString()
	assert.Len(t, from, 1)
	assert.Contains(t, from[0], "Custom Sender")
	assert.Contains(t, from[0], "custom@example.com")
}

func TestGetMessageSetsMessageID(t *testing.T) {
	config.ServicePublicURL.Set("https://tickets.example.com/")
	config.MailerFromEmail.Set("test@example.com")

	opts := &Opts{
		To:          "recipient@example.com",
		Subject:     "Test",
		Message:     "Hello",
		ContentType: ContentTypePlain,
	}

	m := getMessage(opts)

	msgID := m.GetMessageID()
	assert.NotEmpty(t, msgID)
	assert.Contains(t, msgID, "@tickets.example.com>")
}
