// Command seed loads deterministic development/demo fixtures (two tenants,
// users, memberships and devices). It refuses to run against APP_ENV=production
// and requires an administrative DSN.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sambamedia/samba-media/internal/seed"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed: FAILED:", err)
		os.Exit(1)
	}
}

func run() error {
	dsnFlag := flag.String("dsn", "", "administrative PostgreSQL DSN (default: SEED_DATABASE_URL or DATABASE_URL)")
	flag.Parse()

	dsn := strings.TrimSpace(*dsnFlag)
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("SEED_DATABASE_URL"))
	}
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if dsn == "" {
		return fmt.Errorf("no DSN provided (use -dsn, SEED_DATABASE_URL or DATABASE_URL)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := seed.Apply(ctx, dsn, seed.OptionsFromEnv())
	if err != nil {
		return err
	}

	fmt.Println("seed: OK")
	fmt.Printf("  clients: A=%s B=%s\n", res.Clients["A"], res.Clients["B"])
	fmt.Println("  users (DEV ONLY):")
	fmt.Println("    admin@samba.test        platform superadmin, MFA required")
	fmt.Println("    admin-a@samba.test      client_admin of Cliente Demo A, MFA required")
	fmt.Println("    operator-a@samba.test   operator of Cliente Demo A")
	fmt.Println("    operator-b@samba.test   operator of Cliente Demo B")
	fmt.Println("    tech-a@samba.test       technician scoped to Proyecto Norte / Sucursal Centro")
	fmt.Printf("  password: %s (from SEED_PASSWORD; default is dev-only)\n", res.Password)
	fmt.Printf("  TOTP secret admin@samba.test: %s\n", res.AdminMFASecret)
	fmt.Printf("  TOTP secret admin-a@samba.test: %s\n", res.AdminAMFASecret)
	return nil
}
