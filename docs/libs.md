# Bibliotecas

## gopsutil

- **Repositório:** [shirou/gopsutil](https://github.com/shirou/gopsutil)
- **Pacote Go:** `github.com/shirou/gopsutil`
- **Licença:** BSD 3-Clause (mesma do psutil)
- **Versão no projeto:** `v3.21.11+incompatible` (declarada em `api/go.mod`)

### Visão geral

`gopsutil` é uma biblioteca Go para coleta de informações do sistema, inspirada na biblioteca Python [psutil](https://github.com/giampaolo/psutil). Ela permite ler métricas de CPU, memória, disco, rede, processos, host e outros recursos do sistema operacional.

No contexto do **PanelMonitoramentoPC**, a biblioteca é a base natural para obter os dados exibidos no painel de monitoramento.

### Características principais

- **Multiplataforma:** suporta Linux, Windows, macOS, FreeBSD, OpenBSD e Solaris (com suporte parcial em outras plataformas).
- **Implementação em Go puro:** a maior parte das funcionalidades não depende de `cgo`.
- **API por domínio:** métricas organizadas em pacotes como `cpu`, `mem`, `disk`, `net`, `host` e `process`.
- **Estruturas serializáveis:** os retornos costumam ser structs com suporte a JSON, facilitando o envio por API.

### Instalação

Para a versão atualmente declarada no projeto:

```bash
cd api
go get github.com/shirou/gopsutil@v3.21.11+incompatible
```

> Observação: o `go.mod` atual referencia `github.com/shirou/gopsutil v3.21.11+incompatible`, cujo caminho de importação é `github.com/shirou/gopsutil/<pacote>` (sem `/v3`). Em versões module-aware do v3, o caminho passa a ser `github.com/shirou/gopsutil/<pacote>`; na v4, `github.com/shirou/gopsutil/v4/<pacote>`. Ao atualizar, ajuste os imports e valide a compatibilidade.

### Pacotes úteis para o painel

| Pacote | Finalidade | Exemplos de métricas |
| --- | --- | --- |
| `cpu` | Uso e informações da CPU | porcentagem de uso, tempos por CPU, contagem de núcleos, info do processador |
| `mem` | Memória RAM e swap | total, disponível, usada, percentual de uso |
| `disk` | Discos e partições | uso por partição, partições montadas, contadores de I/O |
| `net` | Rede | bytes/pacotes enviados e recebidos, conexões, interfaces |
| `host` | Informações do host | hostname, uptime, boot time, sistema operacional, plataforma |
| `load` | Carga média | load1, load5, load15 (principalmente Unix/Linux) |
| `process` | Processos em execução | PID, nome, CPU, memória, status, linha de comando |

### Exemplos de uso

#### Memória

```go
package main

import (
	"fmt"

	"github.com/shirou/gopsutil/mem"
)

func main() {
	v, err := mem.VirtualMemory()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total: %v, Disponível: %v, Uso: %.2f%%\n", v.Total, v.Available, v.UsedPercent)
}
```

#### CPU

```go
package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/cpu"
)

func main() {
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Uso de CPU: %.2f%%\n", percent[0])
}
```

#### Disco

```go
package main

import (
	"fmt"

	"github.com/shirou/gopsutil/disk"
)

func main() {
	usage, err := disk.Usage("/")
	if err != nil {
		panic(err)
	}

	fmt.Printf("Disco: total=%v usado=%v uso=%.2f%%\n", usage.Total, usage.Used, usage.UsedPercent)
}
```

#### Host

```go
package main

import (
	"fmt"

	"github.com/shirou/gopsutil/host"
)

func main() {
	info, err := host.Info()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Host: %s | OS: %s | Uptime: %ds\n", info.Hostname, info.OS, info.Uptime)
}
```

### Configuração por variáveis de ambiente

A biblioteca permite apontar para diretórios alternativos do sistema, o que é útil em ambientes containerizados ou de testes:

| Variável | Caminho padrão |
| --- | --- |
| `HOST_PROC` | `/proc` |
| `HOST_SYS` | `/sys` |
| `HOST_ETC` | `/etc` |
| `HOST_VAR` | `/var` |
| `HOST_RUN` | `/run` |
| `HOST_DEV` | `/dev` |
| `HOST_ROOT` | `/` |
| `HOST_PROC_MOUNTINFO` | `/proc/N/mountinfo` |

### Boas práticas

- **Tratar erros:** chamadas de sistema podem falhar por permissões, plataforma ou recurso indisponível.
- **Evitar polling excessivo:** colete métricas em intervalos razoáveis para não gerar overhead desnecessário.
- **Cuidado com `cpu.Percent(0, ...)`:** com intervalo zero, o cálculo depende de amostras anteriores; para leituras imediatas mais intuitivas, prefira um intervalo como `time.Second`.
- **Verificar suporte por plataforma:** nem todas as métricas estão disponíveis em todos os sistemas operacionais.
- **Normalizar unidades:** a biblioteca retorna bytes/contadores brutos; converta para GB, MB/s ou porcentagens conforme a necessidade da UI.

### Referências

- [README do gopsutil](https://github.com/shirou/gopsutil/blob/master/README.md)
- [Documentação pkg.go.dev (v4)](https://pkg.go.dev/github.com/shirou/gopsutil/v4)
- [Releases / notas de migração](https://github.com/shirou/gopsutil/releases)
