import { Client } from "@heroiclabs/nakama-js";
import { v4 as uuidv4 } from "uuid";

const isHttps = typeof window !== "undefined" && window.location.protocol === "https:";
const NAKAMA_HOST = import.meta.env.VITE_NAKAMA_HOST || (isHttps ? window.location.hostname : "127.0.0.1");
const NAKAMA_PORT = import.meta.env.VITE_NAKAMA_PORT || (isHttps ? "443" : "7350");
const NAKAMA_SECURE = import.meta.env.VITE_NAKAMA_SECURE === "true" || isHttps;

// Connect to your local or remote Nakama instance
const client = new Client("defaultkey", NAKAMA_HOST, NAKAMA_PORT, NAKAMA_SECURE);

export const authenticate = async (username?: string) => {
    let deviceId = localStorage.getItem("nakama_device_id");
    if (!deviceId) {
        deviceId = uuidv4();
        localStorage.setItem("nakama_device_id", deviceId);
    }

    const session = await client.authenticateDevice(deviceId, true, username);

    if (username) {
        try {
            await client.updateAccount(session, { username: username });
        } catch (e) {
            console.warn("Could not update username (might be taken or unchanged):", e);
        }
    }

    const socket = client.createSocket(NAKAMA_SECURE);
    // Connect socket and keep-alive
    await socket.connect(session, true);

    return { client, session, socket };
};
