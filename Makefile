# Makefile (legacy support, prefer using Taskfile)
.PHONY: help build test clean

help:
	@echo "Please use 'task' instead of 'make'"
	@echo "Install task: https://taskfile.dev"
	@echo ""
	@echo "Common commands:"
	@echo "  task setup        - Setup development environment"
	@echo "  task build        - Build binaries"
	@echo "  task test         - Run tests"
	@echo "  task --list       - Show all available tasks"

build:
	@task build

test:
	@task test

clean:
	@task clean
