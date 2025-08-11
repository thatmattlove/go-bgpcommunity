# `bgpcommunity`
Go Library for BGP Communities

[![Go Reference](https://img.shields.io/badge/godoc-reference-5272B4.svg?style=for-the-badge)](https://pkg.go.dev/go.mdl.wtf/bgpcommunity)

[![GitHub Tag](https://img.shields.io/github/v/tag/thatmattlove/go-bgpcommunity?style=for-the-badge&label=Version)](https://github.com/thatmattlove/go-bgpcommunity/tags) [![Test Status](https://img.shields.io/github/actions/workflow/status/thatmattlove/go-bgpcommunity/test.yml?style=for-the-badge)](https://github.com/thatmattlove/go-bgpcommunity/actions/workflows/test.yml)

`bgpcommunity` is a library for parsing and serializing BGP communities. Currently, only Standard and Large communities are supported.

### Reference

- [RFC 1997: BGP Communities Attribute](https://datatracker.ietf.org/doc/html/rfc1997)
- [RFC 8092: BGP Large Communities Attribute](https://datatracker.ietf.org/doc/html/rfc8092)

## Installation

```
go get -d go.mdl.wtf/bgpcommunity
```

## Usage Examples

```go
standard, err := bgpcommunity.ParseStandard("65000:1")

large, err := bgpcommunity.ParseLarge("65001:65002:65003")
```

![License](https://img.shields.io/github/license/thatmattlove/go-bgpcommunities?color=000&style=for-the-badge)
