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

package commands

import (
	"github.com/spf13/cobra"
)

func newShowCmd() *cobra.Command {
	var (
		fieldsRaw   string
		ticketIDArg int64
	)
	cmd := &cobra.Command{
		Use:   "show <PROJ-NN|#NN|NN> | show --id <ticket id>",
		Short: "Show a ticket by PROJ-NN, #NN, NN (project index), or --id <ticket id>",
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := parseFields(fieldsRaw)
			if err != nil {
				return err
			}
			rt, err := loadRuntime(cmd.Context())
			if err != nil {
				return err
			}
			id, err := rt.ticketID(cmd.Context(), args, ticketIDArg)
			if err != nil {
				return err
			}
			ticket, err := rt.client.GetTicket(cmd.Context(), id)
			if err != nil {
				return err
			}
			return rt.printTicket(cmd.OutOrStdout(), fields, ticket)
		},
	}
	cmd.Args = addTicketIDFlag(cmd, &ticketIDArg)
	addFieldsFlag(cmd, &fieldsRaw)
	return cmd
}
