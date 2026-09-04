# go-huawei-lte-api

Go library to interact with Huawei LTE/4G modems and routers (such as E8372, B310, B525, etc.) via their HiLink XML/JSON HTTP API.
Ported and enhanced from the Python library `huawei-lte-api` (v1.11.0).

## Features

- **Zero External Dependencies**: Built strictly with Go standard library (`net/http`, `crypto`, `encoding/xml`, `encoding/json`).
- **Complete Coverage**:
  - **45 API Groups**: `Net`, `Device`, `Monitoring`, `DialUp`, `SMS`, `WLan`, `User`, `Security`, `Dhcp`, `Pin`, `OnlineUpdate`, etc. (347+ methods).
  - **24 Config Groups**: Factory & device configuration endpoints.
  - **Typed Enums**: Network modes, LTE bands, SMS box types, control modes, auth modes.
- **Robust Authentication**:
  - Supports modern double SHA-256 password hashing with CSRF token salting (`password_type: 4`).
  - Supports legacy Base64 authentication (`password_type: 0`).
- **Automatic Token & Session Management**:
  - Automatic CSRF discovery via HTML meta tags and `/api/webserver/SesTokInfo`.
  - Seamless header token rotation (`__RequestVerificationToken`, `__RequestVerificationTokenone`, `__RequestVerificationTokentwo`).
  - Automatic retry on session expiration / CSRF mismatch (codes 125001, 125002, 125003).
- **RSA Block Encryption**: Support for `encrypt_transmit` sensitive requests (e.g. APN profiles).

## Installation

```bash
go get github.com/suel/go-huawei-lte-api
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	huaweilteapi "github.com/suel/go-huawei-lte-api"
)

func main() {
	client, err := huaweilteapi.NewClient("http://192.168.8.1/", "admin", "your_password")
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	// Query device information
	info, err := client.Device.Information()
	if err != nil {
		log.Fatalf("Device info error: %v", err)
	}
	fmt.Printf("Model: %v, IMEI: %v\n", info["DeviceName"], info["Imei"])

	// Query network signal
	signal, err := client.Device.Signal()
	if err != nil {
		log.Fatalf("Signal error: %v", err)
	}
	fmt.Printf("RSRP: %v, RSSI: %v, Band: %v\n", signal["rsrp"], signal["rssi"], signal["band"])

	// Query Operator and PLMN
	plmn, err := client.Net.CurrentPLMN()
	if err != nil {
		log.Fatalf("PLMN error: %v", err)
	}
	fmt.Printf("Operator: %v (PLMN: %v)\n", plmn["FullName"], plmn["Numeric"])

	// Force IP renewal by re-registering network
	numeric, _ := plmn["Numeric"].(string)
	rat, _ := plmn["Rat"].(string)
	success, err := client.Net.SetRegister("1", numeric, rat)
	if err != nil {
		log.Fatalf("Renew IP error: %v", err)
	}
	fmt.Printf("Network register result: %s\n", success)
}
```

## Running Tests

### Unit Tests
```bash
go test -v ./...
```

### Live Modem Integration Tests
To test against a physical Huawei modem connected to your network:
```bash
MODEM_LIVE_TEST=1 MODEM_GATEWAY="http://192.168.8.1/" MODEM_USER="admin" MODEM_PASS="your_password" go test -v .
```
