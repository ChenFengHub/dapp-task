package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 任务 1：区块链读写 任务目标
// 使用 Sepolia 测试网络实现基础的区块链交互，包括查询区块和发送交易。
// 具体任务
//   1.环境搭建
//     安装必要的开发工具，如 Go 语言环境、 go-ethereum 库。
//     注册 Infura 账户，获取 Sepolia 测试网络的 API Key。
//   2.查询区块
//     编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
//     实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
//     输出查询结果到控制台。
//   3.发送交易
//     准备一个 Sepolia 测试网络的以太坊账户，并获取其私钥。
//     编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
//     构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
//     对交易进行签名，并将签名后的交易发送到网络。
//     输出交易的哈希值。

func main() {

	client, err := ethclient.Dial("wss://hoodi.infura.io/ws/v3/b6a39ba8bb49482fbef08826773901cc")
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("chainId:", chainId)

	// 1. 查询区块
	block, err := client.BlockByNumber(context.Background(), big.NewInt(1043643))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("区块信息如下=============")
	fmt.Println("blockNumber-区块号:", block.Number())
	fmt.Println("blockHash-区块哈希:", block.Hash().Hex())
	fmt.Println("blockTime-区块时间戳:", block.Time())
	fmt.Println("blockTxNum-区块交易数量:", len(block.Transactions()))
	fmt.Println("===========================")

	// 2. 发送交易
	// 2.1 获取发送者私钥+公钥
	privateKey, err := crypto.HexToECDSA("5796fd0431f81a08c68c027475050ac672ad0c6a6f373cb87cc84c16d5430a43")
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Println("fromAddress-发送者地址:", fromAddress)
	fromBalance, err := client.PendingBalanceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fromFloat := new(big.Float)
	fromFloat.SetString(fromBalance.String())
	val1 := new(big.Float).Quo(fromFloat, big.NewFloat(math.Pow10(int(18))))
	fmt.Printf("fromAddress Balance: %f\n", val1) // "balance: 1000.000000"

	// 2.2 获取接收者公钥地址
	toAddress := common.HexToAddress("0xd02dCC7C332Ca9375A85eBBA987aF2af62a57c3b")
	fmt.Println("toAddress-接收者地址:", toAddress)
	toBalance, err := client.PendingBalanceAt(context.Background(), toAddress)
	if err != nil {
		log.Fatal(err)
	}
	toFloat := new(big.Float)
	toFloat.SetString(toBalance.String())
	val2 := new(big.Float).Quo(toFloat, big.NewFloat(math.Pow10(int(18))))
	fmt.Printf("toAddress Balance: %f\n", val2)

	// 2.3 构造交易
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	gasLimit := uint64(21000)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	value := big.NewInt(100000000000000000) // 0.1 ether
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)
	signTx, err := types.SignTx(tx, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		log.Fatal(err)
	}
	if err := client.SendTransaction(context.Background(), signTx); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tx sent: %s\n", signTx.Hash().Hex())
	// 等待交易完成
	receipt, err := waitForReceipt(client, signTx.Hash())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("receipt.Status:", receipt.Status)

	fromBalance2, err := client.PendingBalanceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	fromFloat.SetString(fromBalance2.String())
	valNew1 := new(big.Float).Quo(fromFloat, big.NewFloat(math.Pow10(int(18))))
	fmt.Printf("fromAddress Balance: %f\n", valNew1)

	toBalance2, err := client.PendingBalanceAt(context.Background(), toAddress)
	if err != nil {
		log.Fatal(err)
	}
	toFloat.SetString(toBalance2.String())
	valNew2 := new(big.Float).Quo(toFloat, big.NewFloat(math.Pow10(int(18))))
	fmt.Printf("toAddress Balance: %f\n", valNew2)
}

func waitForReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err == nil {
			return receipt, nil
		}
		if err != ethereum.NotFound {
			return nil, err
		}
		// 等待一段时间后再次查询
		time.Sleep(1 * time.Second)
	}
}

/**
执行结果如下：
chainId: 560048
区块信息如下=============
blockNumber-区块号: 1043643
blockHash-区块哈希: 0x98901282022a3914aa6ca91da6506321c8a81a7eb58b232eb9ec6720474a2974
blockTime-区块时间戳: 1755681024
blockTxNum-区块交易数量: 19
===========================
fromAddress-发送者地址: 0x330e54c537f4b8597AA24E2b11eDE6f8c9a25104
fromAddress Balance: 1.988088
toAddress-接收者地址: 0xd02dCC7C332Ca9375A85eBBA987aF2af62a57c3b
toAddress Balance: 1.753180
tx sent: 0x21b0088ff0687ec50b4dbf99b1c03796cc1be01f5a730edb3a6c613721d2058c
receipt.Status: 1
fromAddress Balance: 1.888062
toAddress Balance: 1.853180
*/
