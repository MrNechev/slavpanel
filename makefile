.PHONY: all deps build stop start restart

all: deps build

deps:
	@echo "Installing dependencies..."
	sudo apt-get update
	sudo apt-get install -y mariadb-server redis-server exiftool

build:
	@echo "pulling updates from repo..."
	git pull
	@echo "Building the Go project..."
	go mod tidy
	go build

stop:
	@echo "stoping service ..."
	sudo systemctl stop slavlab.service

start:
	@echo "starting service ..."
	sudo systemctl start slavlab.service

restart: stop build start
