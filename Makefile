.PHONY: f1go run test check clean demo

f1go:
	blood build -o f1go

run:
	blood run

test:
	blood test

check:
	blood check
	blood lint

clean:
	rm -rf f1go

demo: f1go
	vhs < demo.tape
