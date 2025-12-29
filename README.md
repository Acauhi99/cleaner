# Docker Cleaner

CLI em Go para escanear e limpar recursos não utilizados do Docker.

## O que é

Docker Cleaner analisa containers, imagens, volumes e networks do Docker para identificar recursos não utilizados e permite removê-los de forma segura e interativa.

## Como funciona

O scanner conecta-se ao Docker daemon via socket e:
1. Lista todos os recursos (containers, imagens, volumes, networks)
2. Identifica quais estão em uso através de referências cruzadas
3. Classifica recursos não utilizados por nível de risco
4. Permite remoção interativa com confirmações de segurança

## Instalação

### Requisitos
- Go 1.25+
- Docker instalado e rodando
- Linux, macOS ou WSL2

### Instalação automática
```bash
git clone <repository-url>
cd docker-cleaner
./install.sh
```

### Instalação manual
```bash
go mod download
make build
```

## Como usar

### Escanear recursos
```bash
./bin/docker-cleaner
```

### Limpeza interativa
```bash
./bin/docker-cleaner clean
```

### Opções úteis
```bash
# Simular sem executar
./bin/docker-cleaner clean --dry-run

# Filtrar por idade
./bin/docker-cleaner clean --older-than 30d

# Excluir padrões
./bin/docker-cleaner clean --exclude "prod-*"

# Saída JSON
./bin/docker-cleaner --format json

# Auto-confirmar (para scripts)
./bin/docker-cleaner clean --yes
```

### Flags disponíveis

**Global:**
- `--format` - Formato de saída (text|json)
- `--quiet` - Modo silencioso
- `--only` - Escanear apenas um tipo (containers|images|volumes|networks)

**Clean:**
- `--dry-run` - Simular sem executar
- `--older-than` - Filtrar por idade (ex: 30d, 24h)
- `--exclude` - Padrões de exclusão
- `--yes` - Auto-confirmar

## Desenvolvimento

```bash
make build    # Compilar
make test     # Rodar testes
make lint     # Rodar linter
make deps     # Atualizar dependências
make help     # Ver todos os comandos
```

## Licença

MIT
