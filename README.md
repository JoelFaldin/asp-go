# asp-go (Web Scraper)

A simple web scraper built in [Golang](https://go.dev/), focused on chilean sites. Parses the public HTML of each site and extracts useful information like tech stack, cdns and others. The complete project includes a graphical user interface that interacts with the golang via a simple backend server.

> [!NOTE]  
> The project is currently under construction. Expect bugs, unfinished code and non-passing tests.

## Important

This project is for educational purposes only. It does not collect personal information and has no intentions in doing so.

## Features

* Real-time feedback: Prints to the console the results of processing each url.
* Multi-threading processing: Usage of multiple goroutines in batches to avoid server overloading and improved performance.
* Postgres in docker: Add docker compose file to build a postgres db locally.
* Fully customizable: Add controls to change internal behaviour of the application.
* CLI-first: Run the core application using the CLI.
* Full docker implementation: Add dockerfile to fully build and prepare the application.

### Future plans

* Web frontend: Expose the results live on a web frontend, built using modern technologies.
* Desktop application: Run the app as a native desktop application.

## Project structure

The project follows a traditional Golang folder structure:

### `cmd/`

Entry point of the application. Initializes logging, loads data file, and measure the total operation time.

### `internal/`

The core functionality. Configuration files, logger, fetcher, etc.

* `config/`: Loads the data file and unmarshals the urls.
* `crawler/`: Launches a batch of goroutines that listen a channel of urls.
* `detector/`: Rules that detect each technology.
* `fetcher/`: Sends a `GET` request into a singular URL.
* `logger/`: Helper functions to print information into the console.
* `storage/`: Configures and exposes functions to interact with the database.

## API Details

The API is built using [chi](https://go-chi.io/#/), a lightweight router for Go. It exposes the following endpoints:

* `/health`: Returns `healthy` if the server is alive and running.
* `/api/sites`: Returns a list of sites from the database.
* `/api/sites/{site}`: Returns a unique site and its data.
* `/api/stats/overview`: Returns general stats (total scanned sites, total scans, success rate).
* `/api/stats/technologies`: Returns a ranking of the most used technologies.

## Running the application

The application is a Golang monolith that includes the following components:

1. **CLI**: The scraper that processes domains and saves data to the database. It is executed via `go run ./cmd/scraper`.
2. **API**: An HTTP server that exposes endpoints for querying the stored information. It runs on `localhost:8080` and is executed via `go run ./cmd/api`.
3. **Web Frontend**: Currently under construction, envisioned as the presentation layer that will consume the **API**.

<details>
<summary>Local Execution (no Docker)</summary>

- [Golang 1.27](https://go.dev/doc/devel/release)
- PostgreSQL running locally.
- A `.env` file in the project root containing the following variables:

```
DATABASE_URL=postgres://user:password@localhost/db_name
```

#### Steps

1. Start PostgreSQL locally.
2. Run the CLI:
```
go run ./cmd/scraper
```
3. Run the API:
```
go run ./cmd/api
```
* The API will be available at `http://localhost:8080`.
4. Check everything works. Try hitting the endpoints via CURL or in your browser.

</details>


<details>
<summary>Docker Execution</summary>

Start all the services (PostgreSQL + CLI + API):

```
docker compose up --build
```

This will start three services:

| Service    | Port | Description                       |
|------------|------|-----------------------------------|
| postgres   | 5432 | PostgreSQL database               |
| go-scraper | -    | CLI that connects to the database |
| go-api     | 8080 | API HTTP                          |

Or you can start an individual service specifying the name of the service:

```
docker compose up -d go-api
```

You can stop all the services with this:

```
docker compose down
```

You can also access the PostgreSQL database while it runs:

Start the container:
```
docker compose up -d postgres
```

Check container id and save the first 2 characters:
```
docker ps
```

Enter the container using bash (windows 11) (_aa_ is the id of the container):
```
docker exec -it aa bash
```

Enter the database:
```
psql -U scraper -d scraper_data
```

And you are in! You can now execute queries, like `select * from sites` or `select * from scans`.

</details>


## Flag Usage

The project supports multiple optional flags to control its behaviour. The following list describe and showcases the usage of each flag:

* `--dry-run`: Prints the results to the console, and doesnt store data in the database. You can also run this app without the db running.
Example: `go run .\cmd\scraper --dry-run`

* `--workers`: The amount of concurrent workers in the application. The more the better, but avoid big numbers. Default is 5.
Example: `go run .\cmd\scraper --workers=10`

* `--timeout`: Limits the total time the whole operation can take. Default is 10s.
Example: `go run .\cmd\scraper --timeout=1s`

* `--sitesPath`: Loads the domain list file from an specific location. Default is `./data/domains.json`.
Example: `go run .\cmd\scraper --sitesPath=./data.json`

* `--db`: The connection string for the database. The program prioritizes this value over a value in `.env` file. That means you can pass this flag with a connection string while not having a .env file.
Example: `go run .\cmd\scraper --db=postgres://user:password@localhost:PORT/db_name`

* `--verbose`: Prints additional information about each processed site.
Example: `go run .\cmd\scraper --verbose`

## License

This project uses an *MIT* license. Read it [here](LICENSE)!

## Thanks for visiting!
