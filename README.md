# PanelMonitoramentoPC

Painel web simples para monitoramento em tempo real de recursos do computador (CPU, RAM e disco), com backend em Go e frontend em HTML/CSS/JS.

## Visão geral

O projeto é dividido em duas partes:

- **`api/`**: API HTTP em Go (Gin + gopsutil) que expõe métricas do host.
- **`site/`**: dashboard estático que consome a API e exibe os dados com atualização automática.

## Tecnologias

- [Go](https://go.dev/)
- [Gin](https://github.com/gin-gonic/gin)
- [gopsutil](https://github.com/shirou/gopsutil)
- HTML, CSS e JavaScript (sem build step)

## Estrutura do projeto

```text
.
├── api/
│   ├── infra/
│   │   ├── cpus/
│   │   ├── disk/
│   │   └── ram/
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── docs/
│   └── libs.md
├── site/
│   └── index.html
├── .gitignore
├── Makefile
└── README.md
```

## Pré-requisitos

- Go instalado (compatível com a versão declarada em `api/go.mod`)
- Navegador web

## Como executar

### 1. Iniciar a API

Na raiz do projeto:

```bash
make run
```

Ou manualmente:

```bash
cd api
go run main.go
```

A API sobe por padrão em `http://localhost:8080`.

### 2. Abrir o painel

Abra o arquivo `site/index.html` no navegador.

> O frontend está configurado para consumir `http://localhost:8080` por padrão (constante `API_BASE` em `site/index.html`).

## Endpoints da API

| Método | Rota | Descrição | Formato da resposta |
| --- | --- | --- | --- |
| `GET` | `/cpu` | Uso total da CPU e uso por núcleo | `{ "cpu": <float>, "cores": [<float>, ...] }` |
| `GET` | `/ram/TOTAL` | Memória RAM total (bytes) | `{ "cpu": <uint64> }` |
| `GET` | `/ram/USADA` | Percentual de RAM utilizada | `{ "cpu": <float> }` |
| `GET` | `/disk` | Espaço usado na partição raiz `/` (bytes) | `{ "cpu": <uint64> }` |

## Observações

- A API possui CORS liberado (`*`) para facilitar o uso local do dashboard.
- O painel atualiza automaticamente a cada 30 segundos e permite pausar/retomar a coleta.
- A documentação da biblioteca de métricas está em [`docs/libs.md`](docs/libs.md).
