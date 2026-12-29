<script lang="ts">
    import Button from "../../lib/Button.svelte";
    import {
        players,
        type HostGame,
        gameCancelled,
        gameCode,
    } from "../../service/host/host";

    export let game: HostGame;
    let debugMessage = "";

    function start() {
        game.start();
    }

    function cancel() {
        game.cancel();
    }

    function chooseQuiz() {
        game.returnToQuizSelection();
    }

    function openDebugPlayers(count: number) {
        if (!$gameCode) {
            debugMessage = "Host a game before opening debug players.";
            return;
        }

        const batchId = Date.now();
        let opened = 0;
        for (let index = 1; index <= count; index++) {
            const url = new URL("/", window.location.origin);
            url.searchParams.set("debug", "players");
            url.searchParams.set("code", $gameCode);
            url.searchParams.set("name", `Debug Player ${index}`);

            if (window.open(url, `debug-player-${batchId}-${index}`)) {
                opened++;
            }
        }

        debugMessage =
            opened === 8
                ? "Opened 8 debug player windows."
                : `Opened ${opened} of 8 player windows. Allow pop-ups to open the rest.`;
    }

    const bubblePatterns = [
        { left: "25%", size: 100, delay: 0, duration: 25 },
        { left: "10%", size: 40, delay: 2, duration: 12 },
        { left: "70%", size: 50, delay: 4, duration: 25 },
        { left: "40%", size: 80, delay: 0, duration: 18 },
        { left: "65%", size: 60, delay: 3, duration: 25 },
        { left: "75%", size: 130, delay: 7, duration: 25 },
        { left: "35%", size: 150, delay: 15, duration: 25 },
        { left: "50%", size: 45, delay: 3, duration: 45 },
        { left: "20%", size: 35, delay: 2, duration: 35 },
        { left: "85%", size: 170, delay: 0, duration: 11 },
    ];

    function getBubblePattern(index: number) {
        const pattern = bubblePatterns[index % bubblePatterns.length];
        if (index < bubblePatterns.length) {
            return pattern;
        }

        return {
            ...pattern,
            left: `${5 + ((index * 37) % 85)}%`,
            size: 100,
            duration: 18 + (index % 5) * 2,
        };
    }

    $: bubbles = Array.from(
        { length: Math.max(bubblePatterns.length, $players.length) },
        (_, index) => {
            const pattern = getBubblePattern(index);
            const player = $players[index];

            return {
                ...pattern,
                player,
                animationDelay: player
                    ? -pattern.duration * 0.45
                    : pattern.delay,
            };
        },
    );
</script>

<div
    class="page-background relative isolate min-h-screen w-full overflow-hidden p-8"
>
    <ul class="bubbles" aria-hidden="true">
        {#each bubbles as bubble, i (bubble.player?.id ?? `decoration-${i}`)}
            <li
                style="left: {bubble.left}; width: {bubble.size}px; height: {bubble.size}px; animation-delay: {bubble.animationDelay}s; animation-duration: {bubble.duration}s"
            >
                {#if bubble.player}
                    <span>{bubble.player.name}</span>
                {/if}
            </li>
        {/each}
    </ul>

    <div class="relative z-10 roundered-xl">
        {#if $gameCancelled}
            <div class="text-center text-white roundered-xl">
                <h2 class="text-4xl">Game Cancelled</h2>
                <p class="mt-4">
                    The session is closed and all players have been
                    disconnected.
                </p>
                <div
                    class="actions rounded-xl justify-center sized-box mt-4 flex gap-2"
                >
                    <Button on:click={chooseQuiz}>Choose Quiz</Button>
                </div>
            </div>
        {:else}
            <div class="flex justify-end px-4 gap-4 roundered-xl">
                <Button on:click={() => openDebugPlayers(1)}>
                    Debug: Open 1 Player
                </Button>
                <Button on:click={() => openDebugPlayers(8)}>
                    Debug: Open 8 Players
                </Button>
                <Button on:click={() => openDebugPlayers(16)}>
                    Debug: Open 16 Players
                </Button>
                <Button on:click={start}>Start Game</Button>
                <Button on:click={cancel}>Cancel Game</Button>
            </div>
            {#if debugMessage}
                <p class="mt-3 text-right text-white" role="status">
                    {debugMessage}
                </p>
            {/if}
            <div class="text-center text-white">
                <h2 class="text-4xl">Join with game code</h2>
                <h2 class="mt-4 text-6xl font-bold">{$gameCode}</h2>
            </div>
            <div class="mt-10 text-center text-white">
                {#if $players.length == 0}
                    <p class="text-white">No players have joined yet</p>
                {:else if $players.length == 1}
                    <p class="mt-10 text-center text-white">
                        {$players.length} player is in the lobby
                    </p>
                {:else}
                    <p class="mt-10 text-center text-white">
                        {$players.length} players are in the lobby
                    </p>
                {/if}
            </div>
        {/if}
    </div>
</div>
