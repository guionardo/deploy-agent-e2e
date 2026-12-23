# deploy-agent E2E fixture

Uma API mínima para qualificar o fluxo local do `deploy-agent`.

- `GET /` responde `HELLO OK`;
- `GET /health` responde `OK`;
- a porta vem de `PORT` e o servidor escuta em `127.0.0.1`.

## Execução local

```sh
go run .
curl http://127.0.0.1:8080/
```

O arquivo `deploy-agent.toml` é o manifesto que acompanha o binário no
artefato de release.
