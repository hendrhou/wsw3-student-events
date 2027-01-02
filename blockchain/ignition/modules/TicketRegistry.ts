import { buildModule } from "@nomicfoundation/hardhat-ignition/modules";

export default buildModule("TicketRegistryModule", (m) => {

    const issuer = m.getAccount(0);

    const registry = m.contract("TicketRegistry", [issuer]);

    return { registry };
});