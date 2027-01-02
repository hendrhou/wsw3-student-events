import { network } from "hardhat";
import { keccak256, toHex, isAddress } from "viem";

const { viem } = await network.create();

const address = process.env.TICKET_REGISTRY_ADDRESS;

if (!address || !isAddress(address)) {
    throw new Error("Invalid contract address");
}

const publicClient = await viem.getPublicClient();

const [issuer] = await viem.getWalletClients();

const registry = await viem.getContractAt(
    "TicketRegistry",
    address,
    {
        client: { public: publicClient, wallet: issuer }
    }
);

const ticketHash = keccak256(toHex("demo-ticket-001"));
const eventId = keccak256(toHex("demo-event-001"));

const validBefore = await registry.read.verifyTicket([ticketHash]);

console.log("Ticket valid before:", validBefore);

const txHash = await registry.write.consumeTicket([
    ticketHash,
    eventId
]);

console.log("Transaction hash:", txHash);

const receipt = await publicClient.waitForTransactionReceipt({
    hash: txHash
});

if (receipt.status !== "success") {
    throw new Error("Consumption transaction failed");
}

console.log("Transaction status:", receipt.status);
console.log("Block number:", receipt.blockNumber.toString());

const validAfter = await registry.read.verifyTicket([ticketHash]);

console.log("Ticket valid after:", validAfter);

