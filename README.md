# User Items Service

A microservice that manages user items and user 
balance.

## Dependencies
- Go
- PostgreSQL

## Run & manage (Makefile)

Create a config file
```shell
cp ./.env.todo ./.env 
```

### From scratch
```shell
docker-compose up
```

Create DB tables by running
```shell
make db-reset
```

### Common commands
Start the service locally:
```shell
make run
``` 

Build binary
```shell
make build
```

For more info look into `Makefile`

## Configuration
- Requires a PostgreSQL instance reachable from the service.
- Connection settings are provided via environment variables 
- (see Makefile / .env if present).

## API
### Base path: `/api/v1`

#### Get Items
`GET /items` - Returns a list of items for a user

#### Balance
`POST /balance/transactions` - Charges the user balance (withdraw money)

Request headers:
```http request
Idempotency-Key: <key>
```
Request body: 
```json
{
  "user_id": 1, 
  "type": "withdraw", // also: "deposit"
  "amount": 10.5,
  "currency": "EUR"
}
```

## TODO
- ~~Define contracts, items retrieval via mock~~ 
- ~~Define contracts, balance operations via mock~~
- ~~Implement item retrieval~~
- Implement balance operations
- ~~Storage ports, contracts~~
- Implement PG connect, migrations(?), queries 
- Ensure atomic withdrawals (no negative balance etc)
- ~~Cache~~
- check against the task reqs 
- ~~Take into account the Skinport rate limit~~
