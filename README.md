# Example: storefront backend

This repository is the example of the Offhelm tutorials. It contains one small HTTP API, `orders`, in the folder
`apps/orders`.

| Address | Answer |
| --- | --- |
| `GET /health` | `{"status":"ok"}` |
| `GET /orders` | A list of two orders |

The API listens on port 8080. The variable `PORT` changes the port.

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

Apache License 2.0. Read the file `LICENSE`.

## Source

GitHub has a mirror of this repository. Do not open a pull request there: the changes come from the source.
