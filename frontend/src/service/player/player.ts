import { writable, type Writable } from "svelte/store";
import { NetService, PacketTypes, type Packet, type ConnectPacket, GameState, type ChangeGameStatePacket, type QuestionAnswerPacket, type PlayerRevealPacket, type LeaderboardPacket, type LeaderboardEntry, type PlayerSessionPacket, type JoinErrorPacket } from "../net";

const SESSION_STORAGE_KEY = "kahoot_player_session";

interface StoredPlayerSession {
    code: string;
    name: string;
    playerId?: string;
}

export const gameState: Writable<GameState> = writable(GameState.Lobby);
export const state = gameState;
export const playerName: Writable<string> = writable("");
export const points: Writable<number> = writable(0);
export const totalPoints: Writable<number> = writable(0);
export const answered: Writable<boolean> = writable(false);
export const leaderboard: Writable<LeaderboardEntry[]> = writable([]);
export const intermissionImage: Writable<string | null> = writable(null);
export const intermissionQuestionName: Writable<string | null> = writable(null);
export const gameCancelled: Writable<boolean> = writable(false);
export const joinError: Writable<string | null> = writable(null);

export class PlayerGame {
    private net: NetService;
    private currentSession: StoredPlayerSession | null = null;
    private needsReconnectOnOpen = false;

    constructor(){
        this.net = new NetService();
        this.net.onOpen(() => {
            if (this.needsReconnectOnOpen && this.currentSession) {
                this.needsReconnectOnOpen = false;
                this.sendConnectPacket(this.currentSession);
            }
        });
        this.net.onDisconnect(() => {
            if (this.currentSession) {
                this.needsReconnectOnOpen = true;
            }
        });
        this.net.connect();
        this.net.onPacket(p => this.onPacket(p));

        if (typeof document !== "undefined") {
            document.addEventListener("visibilitychange", () => {
                if (document.visibilityState === "visible" && this.currentSession) {
                    this.net.reconnectNow();
                }
            });
        }
        if (typeof window !== "undefined") {
            const triggerReconnect = () => {
                if (this.currentSession) {
                    this.net.reconnectNow();
                }
            };
            window.addEventListener("focus", triggerReconnect);
            window.addEventListener("online", triggerReconnect);
        }
    }

    private isDebugPlayerTab(): boolean {
        if (typeof window === "undefined") return false;
        const params = new URLSearchParams(window.location.search);
        return params.get("debug") === "players";
    }

    private writeStorage(storage: Storage | undefined, session: StoredPlayerSession | null) {
        if (!storage) return;
        try {
            if (session) {
                storage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session));
            } else {
                storage.removeItem(SESSION_STORAGE_KEY);
            }
        } catch {
            // Ignore storage access errors in restricted contexts.
        }
    }

    private readStorage(storage: Storage | undefined): StoredPlayerSession | null {
        if (!storage) return null;
        try {
            const raw = storage.getItem(SESSION_STORAGE_KEY);
            if (!raw) return null;
            const parsed = JSON.parse(raw) as Partial<StoredPlayerSession>;
            if (typeof parsed.code === "string" && typeof parsed.name === "string" && parsed.code && parsed.name) {
                return {
                    code: parsed.code,
                    name: parsed.name,
                    playerId: typeof parsed.playerId === "string" ? parsed.playerId : undefined,
                };
            }
        } catch {
            // Ignore malformed storage data.
        }
        return null;
    }

    private saveSession(session: StoredPlayerSession | null) {
        this.currentSession = session;
        if (typeof sessionStorage !== "undefined") {
            this.writeStorage(sessionStorage, session);
        }
        if (!this.isDebugPlayerTab() && typeof localStorage !== "undefined") {
            this.writeStorage(localStorage, session);
        }
    }

    private loadSession(): StoredPlayerSession | null {
        if (typeof sessionStorage !== "undefined") {
            const fromSession = this.readStorage(sessionStorage);
            if (fromSession) return fromSession;
        }
        if (!this.isDebugPlayerTab() && typeof localStorage !== "undefined") {
            return this.readStorage(localStorage);
        }
        return null;
    }

    private sendConnectPacket(session: StoredPlayerSession) {
        let packet: ConnectPacket = {
            id: PacketTypes.Connect,
            code: session.code,
            name: session.name,
            playerId: session.playerId,
        };
        this.net.sendPacket(packet);
    }

    tryRestoreSession(): boolean {
        const saved = this.loadSession();
        if (!saved) {
            return false;
        }

        if (this.isDebugPlayerTab() && typeof window !== "undefined") {
            const params = new URLSearchParams(window.location.search);
            const debugCode = params.get("code");
            const debugName = params.get("name");
            if (!debugCode || !debugName || saved.code !== debugCode || saved.name !== debugName) {
                return false;
            }
        }

        gameCancelled.set(false);
        joinError.set(null);
        playerName.set(saved.name);
        this.currentSession = saved;
        this.needsReconnectOnOpen = false;
        this.net.setAutoReconnect(true);
        this.sendConnectPacket(saved);
        return true;
    }

    join(code: string, name: string){
        gameCancelled.set(false);
        joinError.set(null);
        points.set(0);
        totalPoints.set(0);
        answered.set(false);
        leaderboard.set([]);
        playerName.set(name);

        const session: StoredPlayerSession = { code, name };
        this.saveSession(session);
        this.needsReconnectOnOpen = false;
        this.net.setAutoReconnect(true);
        this.sendConnectPacket(session);
    }

    answer(question: number){
        answered.set(true);
        let packet: QuestionAnswerPacket = {
            id: PacketTypes.Answer,
            question: question
        };

        this.net.sendPacket(packet);
    }

    onPacket(packet: Packet){
        switch(packet.id){
            case PacketTypes.CancelGame: {
                this.saveSession(null);
                this.needsReconnectOnOpen = false;
                this.net.setAutoReconnect(false);
                gameCancelled.set(true);
                joinError.set(null);
                gameState.set(GameState.Lobby);
                points.set(0);
                totalPoints.set(0);
                answered.set(false);
                leaderboard.set([]);
                intermissionImage.set(null);
                intermissionQuestionName.set(null);
                break;
            }

            case PacketTypes.JoinError: {
                let data = packet as JoinErrorPacket;
                this.saveSession(null);
                this.needsReconnectOnOpen = false;
                this.net.setAutoReconnect(false);
                joinError.set(data.message);
                gameState.set(GameState.Lobby);
                points.set(0);
                totalPoints.set(0);
                answered.set(false);
                leaderboard.set([]);
                intermissionImage.set(null);
                intermissionQuestionName.set(null);
                break;
            }

            case PacketTypes.ChangeGameState:{
                let data = packet as ChangeGameStatePacket;
                if (data.state === GameState.Play) {
                    answered.set(false);
                }
                gameState.set(data.state);
                break;
            }

            case PacketTypes.PlayerSession: {
                let data = packet as PlayerSessionPacket;
                if (this.currentSession) {
                    this.saveSession({
                        ...this.currentSession,
                        playerId: data.playerId,
                    });
                }
                totalPoints.set(data.totalPoints);
                points.set(data.lastAwardedPoints);
                answered.set(data.answered);
                break;
            }

            case PacketTypes.PlayerReveal:{
                let data = packet as PlayerRevealPacket;
                points.set(data.points);
                totalPoints.update(total => total + data.points);
                break;
            }
            case PacketTypes.Leaderboard:{
                let data = packet as LeaderboardPacket;
                leaderboard.set(data.points);
                if (data.image !== undefined) {
                    intermissionImage.set(data.image || null);
                }
                if (data.questionName !== undefined) {
                    intermissionQuestionName.set(data.questionName || null);
                }
                break;
            }
        }
    }
}