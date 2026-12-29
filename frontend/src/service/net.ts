import type { Player, QuizQuestion } from "../model/quiz";

export enum PacketTypes {
    Connect,
    HostGame,
    QuestionShow,
    ChangeGameState,
    PlayerJoin,
    StartGame,
    Tick,
    Answer,
    PlayerReveal,
    Leaderboard,
    PlayerDisconnect,
    CancelGame,
    EndQuestion,
    PlayerSession,
    JoinError
}

export enum GameState {
    Lobby,
    Play,
    Intermission,
    Reveal,
    End
}

export interface Packet {
    id: PacketTypes;
}

export interface HostGamePacket extends Packet {
    quizId: string;
}

export interface ChangeGameStatePacket extends Packet {
    state: GameState;
}

export interface PlayerJoinPacket extends Packet {
    player: Player;
}

export interface TickPacket extends Packet {
    tick: number;
}

export interface PlayerDisconnectPacket extends Packet {
    playerId: string;
}

export interface ConnectPacket extends Packet {
    code: string;
    name: string;
    playerId?: string;
}

export interface PlayerSessionPacket extends Packet {
    playerId: string;
    totalPoints: number;
    answered: boolean;
    lastAwardedPoints: number;
}

export interface JoinErrorPacket extends Packet {
    message: string;
}

export interface QuestionShowPacket extends Packet {
    question: QuizQuestion;
}

export interface QuestionAnswerPacket extends Packet {
    question: number;
}

export interface PlayerRevealPacket extends Packet {
    points: number;
}

export interface LeaderboardEntry {
    name: string;
    points: number;
}

export interface LeaderboardPacket extends Packet {
    points: LeaderboardEntry[];
    image?: string;
    questionName?: string;
}

export class NetService {

    private webSocket?: WebSocket;
    private textDecoder: TextDecoder = new TextDecoder();
    private textEncoder: TextEncoder = new TextEncoder();
    private pendingPackets: Uint8Array<ArrayBuffer>[] = [];
    private autoReconnect = false;
    private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    private reconnectDelayMs = 500;

    private onPacketCallback?: (packet: any) => void;
    private onOpenCallback?: () => void;
    private onDisconnectCallback?: () => void;

    setAutoReconnect(enabled: boolean) {
        this.autoReconnect = enabled;
        if (!enabled && this.reconnectTimer !== null) {
            clearTimeout(this.reconnectTimer);
            this.reconnectTimer = null;
        }
    }

    onOpen(callback: () => void) {
        this.onOpenCallback = callback;
    }

    onDisconnect(callback: () => void) {
        this.onDisconnectCallback = callback;
    }

    reconnectNow() {
        if (!this.autoReconnect) {
            return;
        }
        if (
            this.webSocket &&
            (this.webSocket.readyState === WebSocket.OPEN ||
                this.webSocket.readyState === WebSocket.CONNECTING)
        ) {
            return;
        }
        if (this.reconnectTimer !== null) {
            clearTimeout(this.reconnectTimer);
            this.reconnectTimer = null;
        }
        this.connect();
    }

    connect(){
        if (
            this.webSocket &&
            (this.webSocket.readyState === WebSocket.OPEN ||
                this.webSocket.readyState === WebSocket.CONNECTING)
        ) {
            return;
        }

        const wsUrl = import.meta.env.VITE_WS_URL
            || `${window.location.protocol === "https:" ? "wss:" : "ws:"}//${window.location.host}/ws`;
        const ws = new WebSocket(wsUrl);
        this.webSocket = ws;

        ws.onopen = () => {
            if (this.webSocket !== ws) return;
            console.log("opened connection");
            this.reconnectDelayMs = 500;
            this.onOpenCallback?.();
            for (const packet of this.pendingPackets) {
                ws.send(packet);
            }
            this.pendingPackets = [];
        };

        ws.onmessage = async (event: MessageEvent) => {
            const arrayBuffer = await event.data.arrayBuffer();
            const bytes = new Uint8Array(arrayBuffer);  
            const packetId = bytes[0];

            const packet = JSON.parse(this.textDecoder.decode(bytes.subarray(1)));

            packet.id = packetId;

            console.log(packetId);
            console.log(packet);

            if(this.onPacketCallback)
                this.onPacketCallback(packet);
        };

        ws.onclose = () => {
            if (this.webSocket !== ws) return;
            this.onDisconnectCallback?.();
            if (!this.autoReconnect) return;

            const delay = this.reconnectDelayMs;
            this.reconnectDelayMs = Math.min(this.reconnectDelayMs * 2, 5000);
            this.reconnectTimer = setTimeout(() => {
                this.reconnectTimer = null;
                this.connect();
            }, delay);
        };
    }

    onPacket(callback: (packet: Packet) => void){
        this.onPacketCallback = callback;
    }

    sendPacket(packet: Packet) {
		const packetId = packet.id;
		const packetData = JSON.stringify(packet, (key, value) =>
            key == "id" ? undefined : value
        );

		const packetIdArray = new Uint8Array([packetId]);
		const packetDataArray = this.textEncoder.encode(packetData);

		const mergedArray = new Uint8Array(
			new ArrayBuffer(packetIdArray.length + packetDataArray.length),
		);
		mergedArray.set(packetIdArray);
		mergedArray.set(packetDataArray, packetIdArray.length);

        if (this.webSocket?.readyState === WebSocket.OPEN) {
            this.webSocket.send(mergedArray);
        } else if (this.webSocket?.readyState === WebSocket.CONNECTING) {
            this.pendingPackets.push(mergedArray);
        } else if (this.autoReconnect) {
            this.pendingPackets.push(mergedArray);
            this.reconnectNow();
        } else {
            throw new Error("Cannot send packet because the WebSocket is not connected.");
        }
	}

}