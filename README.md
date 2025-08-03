# Gator

Hello from gator, a demo RSS feed aggregator service.

## Installing

Ensure Postgres and Go are installed on your system.

```shell
go install https://github.com/pdawson/gator
```

## Running

Create a configuration file at the root of your home folder called `.gatorconfig.json` with the following contents:

```json
{
  "db_url": "postgres://<user>:@<host>:<port>/<dbname>?sslmode=disable",
  "current_user_name": ""
}
```

Ensure the Postgres connection string is valid for your system.