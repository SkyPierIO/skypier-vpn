# Skypier VPN

A decentralized VPN in which users send their internet traffic through machines run by the community.

## Language

**Peer**:
Any participant in the Skypier network. Every **Client** and every **Node** is a Peer.

**Client**:
A **Peer** on a user's device that sends its internet traffic through a **Node**.

**Node**:
A **Peer** that is a VPN endpoint: it accepts **Clients** and carries their traffic to the internet. Where the user interface says "peers" ("Explore peers", "Saved peers"), it means Nodes.
_Avoid_: Server, host, exit node

**Tunnel**:
The active link between a **Client** and a **Node** that carries the Client's internet traffic. A Client has at most one Tunnel at a time; a Node can have many.
_Avoid_: Connection, VPN stream

**Membership**:
The NFT that entitles a user to use Skypier.
_Avoid_: Subscription
