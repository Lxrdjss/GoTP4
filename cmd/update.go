package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newUpdateCmd(st *StorerWrapper) *cobra.Command {
	var first, last, email, phone, company string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Mettre à jour un contact",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id64, _ := strconv.ParseUint(args[0], 10, 0)
			existing, err := st.GetByID(uint(id64))
			if err != nil {
				return err
			}
			if first != "" {
				existing.FirstName = first
			}
			if last != "" {
				existing.LastName = last
			}
			if email != "" {
				existing.Email = email
			}
			if phone != "" {
				existing.Phone = phone
			}
			if company != "" {
				existing.Company = company
			}

			updated, err := st.Update(existing)
			if err != nil {
				return err
			}
			fmt.Printf("✏️  Mis à jour: #%d %s %s\n", updated.ID, updated.FirstName, updated.LastName)
			return nil
		},
	}

	cmd.Flags().StringVar(&first, "first", "", "Nouveau prénom")
	cmd.Flags().StringVar(&last, "last", "", "Nouveau nom")
	cmd.Flags().StringVar(&email, "email", "", "Nouvel email")
	cmd.Flags().StringVar(&phone, "phone", "", "Nouveau téléphone")
	cmd.Flags().StringVar(&company, "company", "", "Nouvelle société")
	return cmd
}