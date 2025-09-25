package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd(st *StorerWrapper) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Lister les contacts",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := st.List()
			if err != nil {
				return err
			}
			if len(items) == 0 {
				fmt.Println("Aucun contact.")
				return nil
			}
			for _, c := range items {
				fmt.Printf("#%d  %s %s  <%s>  %s  %s\n",
					c.ID, c.FirstName, c.LastName, c.Email, c.Phone, c.Company)
			}
			return nil
		},
	}
}