// SPDX-License-Identifier: MIT
pragma solidity ^0.8.39;

contract TicketRegistry {

    enum TicketStatus {
        NotRegistered,
        Issued,
        Used,
        Revoked
    }

    struct Ticket {
        bytes32 eventId;
        TicketStatus status;
    }

    mapping(bytes32 => Ticket) private tickets;

    address public immutable issuer;

    constructor(address issuerAddress) {
        require(issuerAddress != address(0), "Invalid issuer");
        issuer = issuerAddress;
    }

    modifier onlyIssuer() {
        require(msg.sender == issuer, "Only issuer");
        _;
    }

    event TicketIssued(
        bytes32 indexed ticketHash,
        bytes32 indexed eventId
    );

    event TicketConsumed(
        bytes32 indexed ticketHash,
        bytes32 indexed eventId
    );

    event TicketRevoked(
        bytes32 indexed ticketHash,
        bytes32 indexed eventId
    );

    function issueTicket(
        bytes32 ticketHash,
        bytes32 eventId
    ) external onlyIssuer {

        require(ticketHash != bytes32(0), "Invalid ticket hash");
        require(eventId != bytes32(0), "Invalid event ID");

        require(
            tickets[ticketHash].status == TicketStatus.NotRegistered,
            "Ticket already registered"
        );

        tickets[ticketHash] = Ticket({
            eventId: eventId,
            status: TicketStatus.Issued
        });

        emit TicketIssued(ticketHash, eventId);
    }

    function verifyTicket(bytes32 ticketHash)
        external
        view
        returns (bool)
    {
        return tickets[ticketHash].status == TicketStatus.Issued;
    }

    function consumeTicket(
        bytes32 ticketHash,
        bytes32 eventId
    ) external onlyIssuer {

        Ticket storage ticket = tickets[ticketHash];

        require(
            ticket.status == TicketStatus.Issued,
            "Ticket not available"
        );

        require(
            ticket.eventId == eventId,
            "Wrong event"
        );

        ticket.status = TicketStatus.Used;

        emit TicketConsumed(ticketHash, eventId);
    }

    function revokeTicket(bytes32 ticketHash)
        external
        onlyIssuer
    {
        Ticket storage ticket = tickets[ticketHash];

        require(
            ticket.status == TicketStatus.Issued,
            "Ticket not available"
        );

        ticket.status = TicketStatus.Revoked;

        emit TicketRevoked(ticketHash, ticket.eventId);
    }

    function getTicket(bytes32 ticketHash)
        external
        view
        returns (bytes32 eventId, TicketStatus status)
    {
        Ticket storage ticket = tickets[ticketHash];

        return (ticket.eventId, ticket.status);
    }
}