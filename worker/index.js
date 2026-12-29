const START_MESSAGE = new Uint8Array([0xff]);

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    if (url.pathname !== "/ws") {
      return env.ASSETS.fetch(request);
    }

    const room = url.searchParams.get("room");
    const role = url.searchParams.get("role");
    if (!room || (role !== "host" && role !== "guest")) {
      return new Response("room and role must be provided", { status: 400 });
    }

    const roomId = env.ROOMS.idFromName(room);
    return env.ROOMS.get(roomId).fetch(request);
  },
};

export class Room {
  constructor(state) {
    this.state = state;
    this.roles = new Map();
  }

  async fetch(request) {
    const url = new URL(request.url);
    const role = url.searchParams.get("role");

    if (request.headers.get("Upgrade") !== "websocket") {
      return new Response("expected websocket", { status: 426 });
    }
    if (role !== "host" && role !== "guest") {
      return new Response("role must be host or guest", { status: 400 });
    }
    if (this.roles.has(role)) {
      return new Response("role already connected", { status: 409 });
    }

    const pair = new WebSocketPair();
    const client = pair[0];
    const server = pair[1];
    server.accept();

    this.roles.set(role, server);
    server.addEventListener("message", (event) => {
      if (typeof event.data === "string") {
        return;
      }
      const peer = this.roles.get(role === "host" ? "guest" : "host");
      peer?.send(event.data);
    });
    server.addEventListener("close", () => {
      if (this.roles.get(role) === server) {
        this.roles.delete(role);
      }
    });
    server.addEventListener("error", () => {
      if (this.roles.get(role) === server) {
        this.roles.delete(role);
      }
    });

    if (this.roles.has("host") && this.roles.has("guest")) {
      this.roles.get("host").send(START_MESSAGE);
      this.roles.get("guest").send(START_MESSAGE);
    }

    return new Response(null, { status: 101, webSocket: client });
  }
}
