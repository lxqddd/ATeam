# Third-Party Notices

ATeam is distributed under the Apache License 2.0. The full license text is in
the repository root [`LICENSE`](LICENSE) and is shipped inside the packaged
application bundle.

ATeam is built with and derives from the following third-party projects. Their
licenses are reproduced in summary below; the complete license texts are
available in the linked upstream repositories.

## pi

- Project: pi — <https://github.com/badlogic/pi-mono>
- License: MIT
- Usage: the official pi standalone runtime is bundled as a sidecar
  (`Contents/Resources/pi-runtime`) and used as the local agent engine.
  ATeam does not modify pi.

MIT License summary: permission is hereby granted, free of charge, to any
person obtaining a copy of this software and associated documentation files,
to deal in the Software without restriction, including without limitation the
rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
sell copies of the Software, subject to the condition that the copyright
notice and permission notice are included in all copies or substantial
portions of the Software. The Software is provided "as is", without warranty
of any kind, express or implied.

## nomi

- Project: nomi — <https://github.com/Cookieboty/nomi-ai>
- License: MIT
- Usage: theme tokens and the background-layer approach are ported into
  ATeam's frontend, with source comments retained where the derivation is
  direct.

MIT License summary: same terms as above — use, copy, modify, merge, publish,
distribute, sublicense, and/or sell, provided the copyright notice and
permission notice are preserved. The Software is provided "as is", without
warranty of any kind.

## Redistribution

`wails3 package` copies this file and `LICENSE` into
`ATeam.app/Contents/Resources/` so every distributed bundle carries the
application license and these notices.
