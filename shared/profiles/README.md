# Profile exchange contract

The launcher and client can exchange one UTF-8 JSON object per profile using
Draft 2020-12 JSON Schema. The launcher generates the immutable, lower-case
UUIDv4 and derives each game directory as `instances/<id>/` under the
launcher-owned data directory. Profile names are editable display labels and
can repeat. The schema spells out whitespace and control ranges so blank-name
validation agrees across regular-expression engines. Persistence must reject
unsupported schema versions before use and keep each instance's state in its
own directory.

`kind` identifies which configuration the user chose. An automation profile
does not grant any permission to start automation. Enforce competitive
exclusion and explicit session permission at the game bridge.

The fixture set covers two independent profile records. The native profile
store and calls from the launcher and game are tracked in the Foundation
backlog.
