module github.com/Z3-N0/flex-cabo

go 1.26.10

require (
	github.com/Z3-N0/flexlog/v2 v2.0.1
	github.com/google/safehtml v0.1.0
	github.com/magefile/mage v1.17.2
	github.com/nicksnyder/go-i18n/v2 v2.7.0
	golang.org/x/text v0.44.0
)

require (
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)

tool (
	github.com/magefile/mage
	golang.org/x/tools/cmd/stringer
)
