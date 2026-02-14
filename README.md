# User Items Service

A microservice that manages user items and user 
balance.

## Dependencies
- Go
- PostgreSQL

## Run & manage (Makefile)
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
- `GET /items` -
Returns a list of items for a user
- `GET /balance/:user_id` - 
Returns current user balance
- `DELETE /balance/:user_id` - 
Charges the user balance (withdraw money)
- `PUT /balance/:user_id` - 
Tops up the user balance (deposit money)

( ! ) `Amount`/`currency` and request body shape are 
intentionally kept out of this doc 
(will be defined in contracts)

## TODO
- ~~Define contracts, items retrieval via mock~~ 
- Define contracts, balance operations via mock
- Implement item retrieval
- Implement balance operations
- Storage ports, contracts
- Implement PG connect, migrations(?), queries 
- Ensure atomic withdrawals (no negative balance etc)
- Cache
- check against the task reqs 
- (!) Take into account the Skinport rate limit
