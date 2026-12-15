
package main

import (
	"fmt"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"
	"expense-tracker/models/entities"
)

func main() {
	stmts, err := gormschema.New("postgres").Load(
		&models.User{},
		&models.Category{},
		&models.Transaction{},
		&models.Slip{},
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Print(stmts)
}
