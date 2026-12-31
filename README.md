db name is gator

steps to run postgres (for my flake setup):
    - pg_start 
    - psql -h localhost -p 5432 -U postgres
    - pg_stop


Connection string:
    postgres://postgres:@localhost:5432/gator?sslmode=disable


run goose migration:
    goose postgres '<connection_string>' up

    goose postgres postgres://postgres:@localhost:5432/gator?sslmode=disable up up



connect to db from inside psql with `\c gator`
describe tables with `\dt`
db name is gator


sqlc generate
