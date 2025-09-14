package migrate
import (
	"database/sql"
	"log"
	"os"
	"strconv"
	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/sqlite3"
	"github.com/golang-migrate/migrate/source/file"
	_ "github.com/mattn/go-sqlite3"
)
func main() {
	if len(os.Args) < 2 {
    log.Fatal("please provide a migration direction: up, down, or force")
}
direction := os.Args[1]

db, err := sql.Open("sqlite3", "./data.db")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})
if err != nil {
    log.Fatal(err)
}

// Correct file source usage
fSrc, err := (&file.File{}).Open("cmd/migrate/migrations")
if err != nil {
    log.Fatal(err)
}
defer fSrc.Close()

m, err := migrate.NewWithInstance("file", fSrc, "sqlite3", instance)
if err != nil {
    log.Fatal(err)
}
defer m.Close()

switch direction {
case "up":
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        log.Fatal(err)
    }
    log.Println("migrated up successfully")

case "down":
    if err := m.Down(); err != nil && err != migrate.ErrNoChange {
        log.Fatal(err)
    }
    log.Println("migrated down successfully")

case "force":
    if len(os.Args) < 3 {
        log.Fatal("please provide the version number to force, e.g.: go run main.go force 3")
    }
    v, err := strconv.Atoi(os.Args[2])
    if err != nil {
        log.Fatal("invalid version:", err)
    }
    if err := m.Force(v); err != nil {
        log.Fatal("force failed:", err)
    }
    log.Printf("forced database version to %d (dirty flag cleared)\n", v)

default:
    log.Fatal("unknown migration direction, use up, down, or force")
}

}