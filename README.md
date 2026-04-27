# GitHub Events CLI

Uma aplicação CLI em Go para buscar e exibir eventos públicos de um usuário do GitHub.

## Funcionalidades

- Busca eventos públicos do usuário configurado (jadersonmarc)
- Exibe os eventos em formato JSON
- Estrutura modular com cliente HTTP, serviço e handler

## Estrutura do Projeto

```
.
├── cmd/api/
│   └── main.go          # Ponto de entrada da aplicação CLI
├── internal/
│   ├── client/
│   │   ├── client.go    # Cliente HTTP para a API do GitHub
│   │   └── client_test.go
│   ├── handler/
│   │   ├── event.go     # Handler HTTP (para uso futuro com servidor)
│   │   └── event_test.go
│   └── service/
│       ├── event.go     # Interface e structs do serviço
│       ├── event_impl.go # Implementação do serviço
│       └── event_impl_test.go
├── go.mod
└── README.md
```

## Como Usar

### Pré-requisitos

- Go 1.26.1 ou superior

### Instalação

1. Clone o repositório:
   ```bash
   git clone https://github.com/jadersonmarc/github-events.git
   cd github-events
   ```

2. Instale as dependências:
   ```bash
   go mod tidy
   ```

### Execução

Execute o comando para buscar eventos:
```bash
go run cmd/api/main.go github-activity
```

A saída será uma lista de eventos em formato JSON.

### Exemplo de Saída

```json
[
  {
    "id": "1234567890",
    "type": "PushEvent",
    "actor": {
      "id": 12345,
      "login": "jadersonmarc",
      "display_login": "jadersonmarc",
      "gravatar_id": "",
      "url": "https://api.github.com/users/jadersonmarc",
      "avatar_url": "https://avatars.githubusercontent.com/u/12345?"
    },
    "repo": {
      "id": 123456,
      "name": "jadersonmarc/repo-name",
      "url": "https://api.github.com/repos/jadersonmarc/repo-name"
    },
    "payload": {
      "ref": "refs/heads/main",
      "ref_type": "branch",
      "master_branch": "main",
      "description": null,
      "push_id": 1234567890
    },
    "public": true,
    "created_at": "2023-01-01T12:00:00Z"
  }
]
```

## Testes

Execute os testes unitários:
```bash
go test ./...
```

## Dependências

- [Gin](https://github.com/gin-gonic/gin) - Framework web (usado no handler, mas não no CLI atual)

## API do GitHub

Esta aplicação utiliza a [API de Eventos do GitHub](https://docs.github.com/en/rest/activity/events) para buscar eventos públicos do usuário.

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## Licença

Este projeto está sob a licença MIT.