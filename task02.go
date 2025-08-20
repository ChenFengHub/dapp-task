package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	counter "github.com/ChenfengHub/dapp/sol"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 任务 2：合约代码生成 任务目标
// 使用 abigen 工具自动生成 Go 绑定代码，用于与 Sepolia 测试网络上的智能合约进行交互。
// 具体任务
// 	1.编写智能合约
// 		使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
// 		编译智能合约，生成 ABI 和字节码文件。
// 	2.使用 abigen 生成 Go 绑定代码
// 		安装 abigen 工具。
// 		使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
// 	3.使用生成的 Go 绑定代码与合约交互
// 		编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
// 		调用合约的方法，例如增加计数器的值。
// 		输出调用结果。

// 计数器智能合约代码如下
// SPDX-License-Identifier: MIT
// pragma solidity ^0.8.0;
// contract Counter {
//     uint256 public count;
//     function increment() external {
//         count += 1;
//     }
// }

func main() {
	client, err := ethclient.Dial("wss://hoodi.infura.io/ws/v3/b6a39ba8bb49482fbef08826773901cc")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("5796fd0431f81a08c68c027475050ac672ad0c6a6f373cb87cc84c16d5430a43")
	if err != nil {
		log.Fatal(err)
	}

	contractAddress := common.HexToAddress("0x3DCDc794264645634174FA00c6873e898975eC64")

	// 1. 加载合约实例
	instance, err := counter.NewCounter(contractAddress, client)

	if err != nil {
		log.Fatal(err)
	}

	// 2. 调用合约方法
	// 准备交易数据
	contractABI, err := abi.JSON(strings.NewReader(`[{"inputs":[],"name":"count","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"},{"inputs":[],"name":"increment","outputs":[],"stateMutability":"nonpayable","type":"function"}]`))
	if err != nil {
		log.Fatal(err)
	}
	// 2.1 调用方法的data构造
	methodName := "increment"
	input, err := contractABI.Pack(methodName)
	if err != nil {
		log.Fatal(err)
	}
	// 2.2 调用方法的其他参数构造
	nonce, err := client.PendingNonceAt(context.Background(), common.HexToAddress("0x330e54c537f4b8597AA24E2b11eDE6f8c9a25104"))
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	gasLimit := 300000

	// 2.3 创建交易
	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), uint64(gasLimit), gasPrice, input)
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		log.Fatal(err)
	}
	// 2.4 发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}

	_, err1 := waitForReceipt(client, signedTx.Hash())
	if err1 != nil {
		log.Fatal(err)
	}

	// 3. 查询值
	itemsSignature := []byte("count()")
	itemsSelector := crypto.Keccak256(itemsSignature)[:4]
	var callInput []byte
	callInput = append(callInput, itemsSelector...)
	callMsg := ethereum.CallMsg{
		To:   &contractAddress,
		Data: callInput,
	}
	callRes, err := client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("call result: %d\n", new(big.Int).SetBytes(callRes))

	// 4. 通过实例来访问方法和状态变量【通过实例操作合约更常用，90%场景；手动 ABI 保留给特殊情况​​：如需要动态调用或开发通用工具】
	auth, err2 := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err2 != nil {
		log.Fatal(err)
	}
	tx2, err2 := instance.Increment(auth)
	if err2 != nil {
		log.Fatal(err)
	}
	// 等待交易完成
	_, err3 := bind.WaitMined(context.Background(), client, tx2)
	if err3 != nil {
		log.Fatalf("等待交易完成失败: %v", err)
	}

	cnt, err := instance.Count(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sec call result: %d\n", cnt)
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

// 结果
// call result: 14
// sec call result: 15
