# golang-school-basketball

## backend

written in golang

### dependencies
`golang-migrations` used for database migrations:
```
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest 
```

`sqlc` used to generate models and db insert/update/delete functions using migration files:
```
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

add paths to terminal:
```
export PATH=$PATH:$(go env GOPATH)/bin
```

## frontend

written in react with vite

### dependencies