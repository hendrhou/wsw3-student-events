import { loadRemote } from "@module-federation/runtime";
import type { ReactNode } from "react";
import { useParams } from "react-router-dom";
import type { RegistrationResult } from "@campus-pulse/contracts";
import { remote } from "./remote";

/**
 * Route table glue: binds the four domain MFEs' exposed screens to shell
 * routes. Cross-MFE composition points (per design/components.md):
 *  - event detail renders participation-mfe's RegistrationPanel as its actions
 *  - the registration flow renders credentials-mfe's CredentialIssuance on success
 *  - check-in embeds credentials-mfe's CredentialVerifier
 */

const EventCatalogue = remote(() => loadRemote<typeof import("eventsMfe/components")>("eventsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: eventsMfe/components"); return m.EventCatalogue; }));
const EventDetails = remote(() => loadRemote<typeof import("eventsMfe/components")>("eventsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: eventsMfe/components"); return m.EventDetails; }));
const EventEditor = remote(() => loadRemote<typeof import("eventsMfe/components")>("eventsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: eventsMfe/components"); return m.EventEditor; }));
const EventManager = remote(() => loadRemote<typeof import("eventsMfe/components")>("eventsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: eventsMfe/components"); return m.EventManager; }));

const RegistrationFlowScreen = remote(() => loadRemote<typeof import("participationMfe/components")>("participationMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: participationMfe/components"); return m.RegistrationFlow; }));
const RegistrationPanel = remote(() => loadRemote<typeof import("participationMfe/components")>("participationMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: participationMfe/components"); return m.RegistrationPanel; }));
const RegistrationList = remote(() => loadRemote<typeof import("participationMfe/components")>("participationMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: participationMfe/components"); return m.RegistrationList; }));
const CheckInPanel = remote(() => loadRemote<typeof import("participationMfe/components")>("participationMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: participationMfe/components"); return m.CheckInPanel; }));

const TicketWallet = remote(() => loadRemote<typeof import("credentialsMfe/components")>("credentialsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: credentialsMfe/components"); return m.TicketWallet; }));
const CredentialIssuance = remote(() => loadRemote<typeof import("credentialsMfe/components")>("credentialsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: credentialsMfe/components"); return m.CredentialIssuance; }));
const CredentialVerifier = remote(() => loadRemote<typeof import("credentialsMfe/components")>("credentialsMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: credentialsMfe/components"); return m.CredentialVerifier; }));

const ProfilePanel = remote(() => loadRemote<typeof import("peopleMfe/components")>("peopleMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: peopleMfe/components"); return m.ProfilePanel; }));
const TeamManager = remote(() => loadRemote<typeof import("peopleMfe/components")>("peopleMfe/components").then((m) => { if (!m) throw new Error("Remote unavailable: peopleMfe/components"); return m.TeamManager; }));

function useEventId(): string {
  return useParams<{ eventId: string }>().eventId ?? "";
}

// ---------- student area ----------

export function DiscoverPage() {
  return <EventCatalogue />;
}

export function EventPage() {
  const eventId = useEventId();
  return <EventDetails eventId={eventId} actions={<RegistrationPanel eventId={eventId} />} />;
}

export function RegisterPage() {
  const eventId = useEventId();
  return (
    <RegistrationFlowScreen
      eventId={eventId}
      renderCredential={(result: RegistrationResult): ReactNode => <CredentialIssuance {...result} />}
    />
  );
}

export function TicketsPage() {
  return <TicketWallet />;
}

export function ProfilePage() {
  return <ProfilePanel />;
}

// ---------- organiser area ----------

export function ManageEventsPage() {
  return <EventManager />;
}

export function NewEventPage() {
  return <EventEditor mode="create" />;
}

export function EditEventPage() {
  const eventId = useEventId();
  return <EventEditor mode="edit" eventId={eventId} />;
}

export function PreviewEventPage() {
  const eventId = useEventId();
  return <EventDetails eventId={eventId} />;
}

export function RegistrationsPage() {
  const eventId = useEventId();
  return <RegistrationList eventId={eventId} />;
}

export function CheckInPage() {
  const eventId = useEventId();
  return <CheckInPanel eventId={eventId} verifier={<CredentialVerifier />} />;
}

export function TeamPage() {
  return <TeamManager />;
}
