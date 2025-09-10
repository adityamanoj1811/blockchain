# Simple Fabric Chaincode for Civic Issue Tracking

A minimal Hyperledger Fabric chaincode for tracking civic issues, designed to work with the Fabric test network.

## Features

- Create new issues with ID, title, and description
- Query existing issues by ID
- Simple and lightweight implementation

## Prerequisites

- Go 1.18+
- Hyperledger Fabric test network
- Docker and Docker Compose

## Installation

1. Clone this repository:
   ```bash
   git clone https://github.com/yourusername/simple-fabric-chaincode.git
   cd simple-fabric-chaincode
   ```

2. Deploy to Fabric test network:
   ```bash
   cd /path/to/fabric-samples/test-network
   ./network.sh deployCC -ccn simple_chaincode -ccp /path/to/simple-fabric-chaincode -ccl go -c mychannel -ccv 1.0 -ccs 1
   ```

## Usage

### Create a new issue
```bash
peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" -C mychannel -n simple_chaincode -c '{"function":"createIssue","Args":["issue1","Road Repair","Potholes on Main St"]}'
```

### Query an issue
```bash
peer chaincode query -C mychannel -n simple_chaincode -c '{"function":"getIssue","Args":["issue1"]}'
```

## License

MIT

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.
