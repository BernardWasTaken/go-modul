package redovalnica

import "fmt"

type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

type Config struct {
	StOcen   int
	MinOcena int
	MaxOcena int
}

func DefaultConfig() Config {
	return Config{
		StOcen:   6,
		MinOcena: 0,
		MaxOcena: 10,
	}
}

func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int, cfg Config) error {
	if ocena < cfg.MinOcena || ocena > cfg.MaxOcena {
		return fmt.Errorf("ocena %d ni v veljavnem območju (%d-%d)", ocena, cfg.MinOcena, cfg.MaxOcena)
	}

	student, obstaja := studenti[vpisnaStevilka]
	if !obstaja {
		return fmt.Errorf("študent z vpisno številko %s ni na seznamu", vpisnaStevilka)
	}

	student.Ocene = append(student.Ocene, ocena)
	studenti[vpisnaStevilka] = student
	fmt.Printf("Ocena %d dodana študentu %s %s\n", ocena, student.Ime, student.Priimek)
	return nil
}

func IzpisVsehOcen(studenti map[string]Student) {
	fmt.Println("REDOVALNICA:")
	for vpisnaStevilka, student := range studenti {
		fmt.Printf("%s - %s %s: %v\n", vpisnaStevilka, student.Ime, student.Priimek, student.Ocene)
	}
	fmt.Println()
}

func IzpisiKoncniUspeh(studenti map[string]Student, cfg Config) {
	for vpisnaStevilka, student := range studenti {
		povp := povprecje(studenti, vpisnaStevilka, cfg)

		if povp == -1.0 {
			fmt.Printf("%s %s: študent ne obstaja\n", student.Ime, student.Priimek)
			continue
		}

		if povp == 0.0 {
			fmt.Printf("%s %s: premalo ocen (potrebnih vsaj %d)\n", student.Ime, student.Priimek, cfg.StOcen)
			continue
		}

		var komentar string
		if povp >= 9.0 {
			komentar = "Odličen študent!"
		} else if povp >= 6.0 {
			komentar = "Povprečen študent"
		} else {
			komentar = "Neuspešen študent"
		}

		fmt.Printf("%s %s: povprečna ocena %.1f -> %s\n", student.Ime, student.Priimek, povp, komentar)
	}
	fmt.Println()
}

func povprecje(studenti map[string]Student, vpisnaStevilka string, cfg Config) float64 {
	student, obstaja := studenti[vpisnaStevilka]
	if !obstaja {
		return -1.0
	}

	if len(student.Ocene) < cfg.StOcen {
		return 0.0
	}

	vsota := 0
	for _, ocena := range student.Ocene {
		vsota += ocena
	}

	return float64(vsota) / float64(len(student.Ocene))
}
