# CLI de teste de carga (Go)

Ferramenta de linha de comando para disparar requisições HTTP GET contra uma URL, com controle de volume total e concorrência, e relatório ao final da execução.

## Parâmetros

| Flag | Descrição |
|------|-----------|
| `--url` | URL do serviço a ser testado |
| `--requests` | Número total de requisições |
| `--concurrency` | Quantidade de requisições simultâneas |

## Execução local

Pré-requisito: Go 1.22 ou superior.

```bash
go run . --url=https://example.com --requests=100 --concurrency=5
```

Para gerar um binário:

```bash
go build -o stresscli .
./stresscli --url=https://example.com --requests=100 --concurrency=5
```

## Docker

### Build da imagem

Na raiz do repositório:

```bash
docker build -t stresscli .
```

### Executar o teste

```bash
docker run stresscli --url=http://google.com --requests=1000 --concurrency=10
```

Substitua `stresscli` pelo nome da tag que você usou no `docker build`.

## Relatório

Ao terminar, o programa imprime:

- tempo total da execução;
- quantidade total de requisições concluídas;
- quantidade de respostas com status HTTP 200;
- distribuição dos demais códigos de status (incluindo falhas de rede, agrupadas quando não há código HTTP).

## Licença

Uso livre para o desafio / projeto em questão.
