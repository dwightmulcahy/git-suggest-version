.PHONY: test
test:
	bash -n git-suggest-version
	python3 -m unittest discover -s tests -v
