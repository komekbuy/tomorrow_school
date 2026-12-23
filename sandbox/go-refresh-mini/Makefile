# Short commands for the project: make run, make test, make fmt.
# Короткие команды для проекта: make run, make test, make fmt.

.PHONY: run test fmt

# Run the program on the first sample with the --lang flag.
# Запустить программу на первом примере с флагом --lang.
run:
	go run . samples/sample1.in.txt result.txt --lang

# Run the tests of all packages.
# Запустить тесты всех пакетов.
test:
	go test ./...

# Put the code into the standard Go format.
# Привести код к стандартному оформлению Go.
fmt:
	go fmt ./...