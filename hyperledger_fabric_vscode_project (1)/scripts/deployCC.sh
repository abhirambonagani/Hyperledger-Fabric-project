
#!/bin/bash
echo "Deploying chaincode..."
./network.sh deployCC -ccn assetcc -ccp ../chaincode/asset-chaincode-go -ccl go
