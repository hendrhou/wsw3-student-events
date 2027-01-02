// SPDX-License-Identifier: MIT
pragma solidity ^0.8.39;

import {TicketRegistry} from "./TicketRegistry.sol";

contract TicketRegistryTest {

    TicketRegistry private registry;

    bytes32 private constant TICKET_HASH =
        keccak256("ticket-test-001");

    bytes32 private constant EVENT_ID =
        keccak256("event-test-001");

    function setUp() public {
        registry = new TicketRegistry(address(this));
    }

    function testUnknownTicket() public view {
        bool valid = registry.verifyTicket(TICKET_HASH);

        require(!valid, "Unknown ticket should be invalid");
    }

    function testIssueTicket() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        bool valid = registry.verifyTicket(TICKET_HASH);

        require(valid, "Issued ticket should be valid");

        (bytes32 eventId, TicketRegistry.TicketStatus status) =
            registry.getTicket(TICKET_HASH);

        require(eventId == EVENT_ID, "Incorrect event ID");

        require(
            status == TicketRegistry.TicketStatus.Issued,
            "Incorrect ticket status"
        );
    }

    function testConsumeTicket() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        registry.consumeTicket(TICKET_HASH, EVENT_ID);

        bool valid = registry.verifyTicket(TICKET_HASH);

        require(!valid, "Consumed ticket should be invalid");

        (, TicketRegistry.TicketStatus status) =
            registry.getTicket(TICKET_HASH);

        require(
            status == TicketRegistry.TicketStatus.Used,
            "Ticket should be marked as used"
        );
    }

    function testDoubleIssue() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        try registry.issueTicket(TICKET_HASH, EVENT_ID) {
            revert("Duplicate issuance should fail");

        } catch Error(string memory reason) {

            require(
                keccak256(bytes(reason)) ==
                keccak256(bytes("Ticket already registered")),
                "Unexpected error"
            );
        }
    }

    function testDoubleConsumption() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        registry.consumeTicket(TICKET_HASH, EVENT_ID);

        try registry.consumeTicket(TICKET_HASH, EVENT_ID) {
            revert("Double consumption should fail");

        } catch Error(string memory reason) {

            require(
                keccak256(bytes(reason)) ==
                keccak256(bytes("Ticket not available")),
                "Unexpected error"
            );
        }
    }

    function testWrongEvent() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        bytes32 wrongEvent = keccak256("another-event");

        try registry.consumeTicket(TICKET_HASH, wrongEvent) {
            revert("Wrong event consumption should fail");

        } catch Error(string memory reason) {

            require(
                keccak256(bytes(reason)) ==
                keccak256(bytes("Wrong event")),
                "Unexpected error"
            );
        }

        require(
            registry.verifyTicket(TICKET_HASH),
            "Ticket should remain available"
        );
    }

    function testRevokeTicket() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        registry.revokeTicket(TICKET_HASH);

        require(
            !registry.verifyTicket(TICKET_HASH),
            "Revoked ticket should be invalid"
        );

        (, TicketRegistry.TicketStatus status) =
            registry.getTicket(TICKET_HASH);

        require(
            status == TicketRegistry.TicketStatus.Revoked,
            "Incorrect ticket status"
        );
    }

    function testConsumeRevokedTicket() public {

        registry.issueTicket(TICKET_HASH, EVENT_ID);

        registry.revokeTicket(TICKET_HASH);

        try registry.consumeTicket(TICKET_HASH, EVENT_ID) {
            revert("Revoked ticket consumption should fail");

        } catch Error(string memory reason) {

            require(
                keccak256(bytes(reason)) ==
                keccak256(bytes("Ticket not available")),
                "Unexpected error"
            );
        }
    }

    function testUnauthorizedIssue() public {

        address otherIssuer = address(0xBEEF);

        TicketRegistry restrictedRegistry =
            new TicketRegistry(otherIssuer);

        try restrictedRegistry.issueTicket(TICKET_HASH, EVENT_ID) {
            revert("Unauthorized issuance should fail");

        } catch Error(string memory reason) {

            require(
                keccak256(bytes(reason)) ==
                keccak256(bytes("Only issuer")),
                "Unexpected error"
            );
        }
    }
}

