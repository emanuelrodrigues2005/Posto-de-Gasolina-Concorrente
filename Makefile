
APP_NAME=gas-station
MAIN_FILE=main.go
.DEFAULT_GOAL := help

ifeq ($(OS),Windows_NT)
    EXT = .exe
    RM_FILE = del /Q /F
    RM_DIR = rmdir /S /Q
    BIN_PATH = bin\$(APP_NAME)$(EXT)
    TMP_PATH = tmp
    FIX_ERROR = 2>NUL || ver>nul
else
    EXT =
    RM_FILE = rm -f
    RM_DIR = rm -rf
    BIN_PATH = bin/$(APP_NAME)
    TMP_PATH = tmp
    FIX_ERROR =
endif

install:
	@echo ">>> Instalando dependencias e ferramentas..."
	go mod download
	go install github.com/air-verse/air@latest
	@echo ">>> Tudo pronto! Pode rodar 'make dev'"

dev:
	air

run:
	go run $(MAIN_FILE)

build:
	@echo ">>> Compilando o binario..."
	go build -o bin/$(APP_NAME)$(EXT) $(MAIN_FILE)
	@echo ">>> Build finalizado em bin/$(APP_NAME)$(EXT)"

test:
	@echo ">>> Executando testes unitarios..."
	go test -v ./...
	@echo ">>> Testes concluidos."

race:
	@echo ">>> Executando com Race Detector..."
	go run -race $(MAIN_FILE)

clean:
	@echo ">>> Limpando cache do Go..."
	go clean
	@echo ">>> Removendo binarios e arquivos temporarios..."
	-$(RM_FILE) "$(BIN_PATH)" $(FIX_ERROR)
	-$(RM_DIR) "$(TMP_PATH)" $(FIX_ERROR)
	@echo ">>> Limpeza concluida."

help:
	@echo.
	@echo "--- COMANDOS DISPONIVEIS (GAS STATION) ---"
	@echo "make install   : Instala tudo (libs + air) - Use na primeira vez"
	@echo "make dev       : Roda em modo desenvolvimento (Hot Reload)"
	@echo "make build     : Gera o executavel na pasta bin/"
	@echo "make run       : Roda o projeto uma vez"
	@echo "make test      : Roda os testes unitarios"
	@echo "make race      : Roda com Race Detector (detecta race conditions)"
	@echo "make clean     : Remove executaveis antigos"
	@echo.