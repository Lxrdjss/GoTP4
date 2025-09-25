package cmd

import (
	"fmt"

	"github.com/moudjane/crm/internal/contact"
	"github.com/spf13/cobra"
)

func newAddCmd(st *StorerWrapper) *cobra.Command {
	var first, last, email, phone, company string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Ajouter un contact",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := contact.Contact{
				FirstName: first,
				LastName:  last,
				Email:     email,
				Phone:     phone,
				Company:   company,
			}
			created, err := st.Add(c)
			if err != nil {
				return err
			}
			fmt.Printf("✅ Ajouté: #%d %s %s\n", created.ID, created.FirstName, created.LastName)
			return nil
		},
	}

	cmd.Flags().StringVar(&first, "first", "", "Prénom (requis)")
	cmd.Flags().StringVar(&last, "last", "", "Nom (requis)")
	cmd.Flags().StringVar(&email, "email", "", "Email")
	cmd.Flags().StringVar(&phone, "phone", "", "Téléphone")
	cmd.Flags().StringVar(&company, "company", "", "Société")
	_ = cmd.MarkFlagRequired("first")
	_ = cmd.MarkFlagRequired("last")
	return cmd
}