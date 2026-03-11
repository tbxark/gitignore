.PHONY:
update:
	curl -sS https://www.toptal.com/developers/gitignore/api/list?format=json | jq -r '.[].name' | sort > assets/gitignore.json