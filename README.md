# evm-log-diff

Decode one Ethereum log with two contract ABIs and compare the fields an indexer would store. The Go CLI runs offline and uses Geth's ABI decoder.

## Try it with Alice and Bob

Alice pays Bob 100 units. Between contract versions, the developer moves `indexed` from the payer to the recipient.

```solidity
// V1
event Routed(address indexed payer, address recipient, uint256 amount);

// V2
event Routed(address payer, address indexed recipient, uint256 amount);
```

Both versions have the signature `Routed(address,address,uint256)`, two topics and 64 bytes of data. In the [synthetic V2 log](examples/routed/log.json), topic 1 contains Bob's address (`0x2222…2222`). The data contains Alice's address (`0x1111…1111`) followed by the amount. An indexer using V1 accepts the log and reverses the direction of payment. [Solidity event encoding](https://docs.soliditylang.org/en/latest/abi-spec.html#events)

From the repository root with Go 1.25 or newer:

```sh
go build -o evm-log-diff .
./evm-log-diff --old examples/routed/v1.json \
  --new examples/routed/v2.json --log examples/routed/log.json
```

```text
Routed(address,address,uint256)
FIELD      OLD                                         NEW                                         RESULT
payer      0x2222222222222222222222222222222222222222  0x1111111111111111111111111111111111111111  changed
recipient  0x1111111111111111111111111111111111111111  0x2222222222222222222222222222222222222222  changed
amount     100                                         100                                         same
```

The demo exits with code 1 because two fields changed. Pass `examples/routed/v2.json` as both ABIs to see the same log decode identically and exit with code 0.

## Use your own log

Pass two JSON ABI arrays and a single receipt log object containing `topics` and hex `data`. For a compiler artifact, extract its `abi` array first. For a transaction receipt, select one item from its `logs` array. Extra receipt-log fields such as `address` and `blockNumber` are ignored.

Each decoder selects a non-anonymous event by the full signature hash in topic 0, checks the indexed topic count and reads the canonical ABI-encoded data. Indexed strings, bytes, arrays and tuples appear as Keccak hashes because the topic contains only their hash. The comparison aligns fields by declaration order and marks a change in the field name or decoded value. Its result applies to the supplied log.

| Exit | Meaning |
| ---: | --- |
| 0 | Both ABIs decoded the log with identical fields and values. |
| 1 | Both decoded the log and at least one field differs. |
| 2 | Invalid input or a decode failure. If only one decoder succeeds, its fields are printed alongside the other side's error. |

Run the tests with `go test ./...`.
