package config

import (
	"flag"
	"os"
	"strconv"
	"time"
)

type Flags struct {
	DryRun    bool
	Workers   int
	Timeout   time.Duration
	SitesPath string
	DB        string
	Verbose   bool
}

func ParseFlags() Flags {
	// Configurar flags:
	dryRun := flag.Bool("dry-run", false, "prints results to the console and doesnt save data into the database")
	workers := flag.Int("workers", 5, "amount of concurrent workers")
	timeout := flag.Duration("timeout", 10*time.Second, "timeout per request")
	sitesPath := flag.String("sites", "./data/domains.json", "route to domains file")
	db := flag.String("db", "", "connection string for the database")
	verbose := flag.Bool("verbose", false, "prints to the console detailed information about each operation")
	flag.Parse()

	// Parsear las flags desde el .env para que tomen preferencia sobre los argumentos de la cli:
	if envDry := os.Getenv("DRY_RUN"); envDry != "" {
		if b, err := parseBool(envDry); err == nil {
			*dryRun = b
		}
	}

	if envWorkers := os.Getenv("WORKERS"); envWorkers != "" {
		if n, err := strconv.Atoi(envWorkers); err == nil {
			*workers = n
		}
	}

	if envTimeout := os.Getenv("TIMEOUT"); envTimeout != "" {
		if secs, err := strconv.Atoi(envTimeout); err == nil && secs > 0 {
			*timeout = time.Duration(secs) * time.Second
		}
	}

	if envSites := os.Getenv("SITES_PATH"); envSites != "" {
		*sitesPath = envSites
	}

	if envDb := os.Getenv("DB"); envDb != "" {
		*db = envDb
	}

	if envVerbose := os.Getenv("VERBOSE"); envVerbose != "" {
		if b, err := strconv.ParseBool(envVerbose); err == nil {
			*verbose = b
		}
	}

	flags := Flags{
		DryRun:    *dryRun,
		Workers:   *workers,
		Timeout:   *timeout,
		SitesPath: *sitesPath,
		DB:        *db,
		Verbose:   *verbose,
	}

	return flags
}

func parseBool(s string) (bool, error) {
	return strconv.ParseBool(s)
}
