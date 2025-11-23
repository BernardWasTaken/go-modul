package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v3"
	"github.com/yourusername/redovalnica-module/redovalnica"
)

func main() {
	var stOcen int64 = 6
	var minOcena int64 = 0
	var maxOcena int64 = 10

	cmd := &cli.Command{
		Name:  "redovalnica",
		Usage: "Upravljanje z ocenami študentov",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:        "stOcen",
				Usage:       "Najmanjše število ocen potrebnih za pozitivno oceno",
				Value:       6,
				Destination: &stOcen,
			},
			&cli.IntFlag{
				Name:        "minOcena",
				Usage:       "Najmanjša možna ocena",
				Value:       0,
				Destination: &minOcena,
			},
			&cli.IntFlag{
				Name:        "maxOcena",
				Usage:       "Največja možna ocena",
				Value:       10,
				Destination: &maxOcena,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg := redovalnica.Config{
				StOcen:   int(stOcen),
				MinOcena: int(minOcena),
				MaxOcena: int(maxOcena),
			}
			return run(cfg)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func run(cfg redovalnica.Config) error {
	studenti := make(map[string]redovalnica.Student)

	studenti["63210001"] = redovalnica.Student{
		Ime:     "Ana",
		Priimek: "Novak",
		Ocene:   []int{10, 9, 8, 9, 10, 9},
	}

	studenti["63210002"] = redovalnica.Student{
		Ime:     "Boris",
		Priimek: "Kralj",
		Ocene:   []int{6, 7, 5, 8, 6, 7},
	}

	studenti["63210003"] = redovalnica.Student{
		Ime:     "Janez",
		Priimek: "Novak",
		Ocene:   []int{4, 5, 3, 5, 4, 6},
	}

	redovalnica.IzpisVsehOcen(studenti)

	fmt.Println("--- Dodajanje novih ocen ---")
	if err := redovalnica.DodajOceno(studenti, "63210001", 10, cfg); err != nil {
		fmt.Printf("Napaka: %v\n", err)
	}
	if err := redovalnica.DodajOceno(studenti, "63210002", 9, cfg); err != nil {
		fmt.Printf("Napaka: %v\n", err)
	}
	if err := redovalnica.DodajOceno(studenti, "63210003", 5, cfg); err != nil {
		fmt.Printf("Napaka: %v\n", err)
	}
	fmt.Println()

	fmt.Println("--- Posodobljena redovalnica ---")
	redovalnica.IzpisVsehOcen(studenti)

	fmt.Println("--- Končni uspeh ---")
	redovalnica.IzpisiKoncniUspeh(studenti, cfg)

	return nil
}
