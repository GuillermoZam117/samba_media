// Command migrate applies the embedded PostgreSQL migrations and can enable
// the application role login. It must run with an administrative DSN.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sambamedia/samba-media/db/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate: FAILED:", err)
		os.Exit(1)
	}
}

func run() error {
	dsnFlag := flag.String("dsn", "", "administrative PostgreSQL DSN (default: MIGRATE_DATABASE_URL or DATABASE_URL)")
	target := flag.Int("target", 0, "target migration version (0 = latest)")
	status := flag.Bool("status", false, "print current and latest version, then exit")
	ensureLogin := flag.Bool("ensure-app-login", false, "enable LOGIN on samba_app with APP_DB_PASSWORD")
	appPasswordFlag := flag.String("app-password", "", "password for samba_app (prefer APP_DB_PASSWORD env)")
	flag.Parse()

	dsn := strings.TrimSpace(*dsnFlag)
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("MIGRATE_DATABASE_URL"))
	}
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if dsn == "" {
		return fmt.Errorf("no DSN provided (use -dsn, MIGRATE_DATABASE_URL or DATABASE_URL)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	latest, err := migrations.LatestVersion()
	if err != nil {
		return err
	}

	if *status {
		current, err := migrations.CurrentVersion(ctx, dsn)
		if err != nil {
			return err
		}
		fmt.Printf("migrate: current=%d latest=%d\n", current, latest)
		return nil
	}

	applied, err := migrations.Migrate(ctx, dsn, *target)
	if err != nil {
		return err
	}
	fmt.Printf("migrate: applied through version %d (latest=%d)\n", applied, latest)

	if *ensureLogin {
		password := strings.TrimSpace(*appPasswordFlag)
		if password == "" {
			password = os.Getenv("APP_DB_PASSWORD")
		}
		if password == "" {
			return fmt.Errorf("APP_DB_PASSWORD (or -app-password) is required with -ensure-app-login")
		}
		if err := migrations.EnsureAppLogin(ctx, dsn, password); err != nil {
			return err
		}
		fmt.Println("migrate: samba_app login enabled")
	}
	return nil
}
