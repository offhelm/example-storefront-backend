# Example: storefront backend

This repository is the example of the Offhelm tutorials. It contains one small HTTP API, `orders`, in the folder
`apps/orders`, and one small web app, `shop`, in the folder `apps/shop`.

| Address | Answer |
| --- | --- |
| `GET /health` | `{"status":"ok"}` |
| `GET /orders` | A list of two orders |

The API listens on port 8080. The variable `PORT` changes the port. The variable `LOG_LEVEL` is in the first log line.

The folder `apps/shop` contains a small web app. It shows the orders that it gets from the API. The variable
`ORDERS_URL` gives the address of the API.

## Run the API on your computer

```bash
cd apps/orders
go run .
```

In an other terminal:

```bash
curl http://localhost:8080/health
```

## Use this repository in a tutorial

Copy the repository into the Git forge of your team. The first tutorial gives the commands.

## License

MIT License. Read the file `LICENSE`.

## Source

GitHub has a mirror of this repository. Do not open a pull request there: the changes come from the source.
