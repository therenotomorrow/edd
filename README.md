# edd

**edd** is the complete project for Go Event-Driven v2.0 course, you could find more here: [link](https://threedots.tech/event-driven/).

## Development

### System Requirements

```shell
go version
# go version go1.26.0 or higher

just --version
# just 1.47.0 or higher (https://just.systems)

psql --version
# psql (PostgreSQL) 17.6

redis-server --version
# Redis server v=6.2.0
```

### Download sources

```shell
PROJECT_ROOT=edd
git clone https://github.com/therenotomorrow/edd.git "$PROJECT_ROOT"
cd "$PROJECT_ROOT"
```

### Setup dependencies

```shell
# install dependencies
go mod tidy

# check code integrity
just install code # see other recipes by calling `just`

# run dependent services
just postgres
just redis
just gateway

# setup safe development (optional)
git config --local core.hooksPath .githooks
```

### Testing

Integration and component tests provided by the [Three Dots Labs](https://threedots.tech) platform. There are no unit tests.

## License

MIT License. See the [LICENSE](./LICENSE) file for details.
