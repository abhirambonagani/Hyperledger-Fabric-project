
#!/bin/bash
echo "Invoking chaincode to create asset..."
peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com     --tls --cafile ${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem     -C mychannel -n assetcc --peerAddresses localhost:7051     --tlsRootCertFiles ${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt     -c '{"Args":["CreateAsset","asset1","{\"DEALERID\":\"D1001\",\"MSISDN\":\"9876543210\",\"MPIN\":\"1234\",\"BALANCE\":5000,\"STATUS\":\"Active\",\"TRANSAMOUNT\":0,\"TRANSTYPE\":\"Create\",\"REMARKS\":\"Initial Deposit\"}"]}'
