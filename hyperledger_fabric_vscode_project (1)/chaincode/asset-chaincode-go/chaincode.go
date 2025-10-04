
package main

import (
    "encoding/json"
    "fmt"
    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct {
    contractapi.Contract
}

type Asset struct {
    DEALERID    string  `json:"DEALERID"`
    MSISDN      string  `json:"MSISDN"`
    MPIN        string  `json:"MPIN"`
    BALANCE     float64 `json:"BALANCE"`
    STATUS      string  `json:"STATUS"`
    TRANSAMOUNT float64 `json:"TRANSAMOUNT"`
    TRANSTYPE   string  `json:"TRANSTYPE"`
    REMARKS     string  `json:"REMARKS"`
}

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
    return nil
}

func (s *SmartContract) CreateAsset(ctx contractapi.TransactionContextInterface, id string, assetJSON string) error {
    exists, err := s.AssetExists(ctx, id)
    if err != nil {
        return err
    }
    if exists {
        return fmt.Errorf("asset %s already exists", id)
    }

    return ctx.GetStub().PutState(id, []byte(assetJSON))
}

func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {
    assetJSON, err := ctx.GetStub().GetState(id)
    if err != nil {
        return nil, fmt.Errorf("failed to read asset: %v", err)
    }
    if assetJSON == nil {
        return nil, fmt.Errorf("asset %s does not exist", id)
    }

    var asset Asset
    err = json.Unmarshal(assetJSON, &asset)
    if err != nil {
        return nil, err
    }

    return &asset, nil
}

func (s *SmartContract) AssetExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
    assetJSON, err := ctx.GetStub().GetState(id)
    if err != nil {
        return false, err
    }
    return assetJSON != nil, nil
}

func (s *SmartContract) GetAssetHistory(ctx contractapi.TransactionContextInterface, id string) ([]string, error) {
    resultsIterator, err := ctx.GetStub().GetHistoryForKey(id)
    if err != nil {
        return nil, err
    }
    defer resultsIterator.Close()

    var history []string
    for resultsIterator.HasNext() {
        response, err := resultsIterator.Next()
        if err != nil {
            return nil, err
        }
        history = append(history, string(response.Value))
    }
    return history, nil
}

func main() {
    chaincode, err := contractapi.NewChaincode(new(SmartContract))
    if err != nil {
        panic(err.Error())
    }

    if err := chaincode.Start(); err != nil {
        panic(err.Error())
    }
}
