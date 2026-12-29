<script lang="ts">
    import Button from "../../lib/Button.svelte";
    import Leaderboard from "../../lib/Leaderboard.svelte";
    import {
        HostGame,
        intermissionImage,
        leaderboard,
        intermissionQuestionName,
        currentQuestion,
        tick,
    } from "../../service/host/host";
    import { apiService } from "../../service/api";
    import { sanitizeRichText } from "../../lib/richText";
    import { fitText } from "../../lib/fitText";

    export let game: HostGame;

    function skip() {
        game.start();
    }

    $: displayImage =
        $intermissionImage || $currentQuestion?.intermissionImage || "";
    $: questionName = $intermissionQuestionName || $currentQuestion?.name || "";
    $: questionAnswer =
        $currentQuestion?.choices
            .filter((choice) => choice.correct)
            .map((choice) => choice.name)
            .filter((answer) => answer.trim().length > 0)
            .join(", ") || "";
</script>

<div
    class="page-background relative isolate flex h-dvh min-h-0 w-full flex-col overflow-hidden text-white"
>
    <ul class="bubbles" aria-hidden="true">
        {#each [100, 40, 50, 80, 60, 130, 150, 45, 35, 170] as size, i}
            <li
                style="left: {10 +
                    ((i * 37) %
                        80)}%; width: {size}px; height: {size}px; animation-delay: {i *
                    1.5}s; animation-duration: {12 + ((i * 7) % 20)}s"
            ></li>
        {/each}
    </ul>
    <!-- Top Header Bar -->
    <div
        class="relative z-10 flex shrink-0 items-center justify-between border-b border-white/10 bg-black/20 px-10 py-6 backdrop-blur-sm"
    >
        <div class="flex items-center gap-4">
            <span
                class="bg-yellow-400 text-purple-950 px-3.5 py-1 rounded-full text-sm font-extrabold tracking-wider uppercase shadow-md"
            >
                Intermission
            </span>
        </div>
        <div class="flex items-center gap-4">
            {#if $tick > 0}
                <div
                    class="flex items-center gap-1.5 bg-white/10 px-4 py-1.5 rounded-full border border-white/15 text-sm font-semibold"
                >
                    <svg
                        class="w-4 h-4 text-yellow-300 animate-spin-slow"
                        fill="none"
                        stroke="currentColor"
                        viewBox="0 0 24 24"
                    >
                        <circle cx="12" cy="12" r="10" stroke-width="2" />
                        <polyline
                            points="12 6 12 12 16 14"
                            stroke-width="2"
                            stroke-linecap="round"
                        />
                    </svg>
                    <span>{$tick}s</span>
                </div>
            {/if}
            <Button on:click={skip}>Next Question</Button>
        </div>
    </div>

    <div
        class="relative z-10 flex shrink-0 flex-col items-center justify-center gap-2 px-6 pt-3 text-center"
    >
        {#if questionName}
            <div
                class="flex h-[14vh] min-h-16 max-h-36 w-full items-center justify-center overflow-hidden"
            >
                <div
                    use:fitText={60}
                    class="rich-text-content w-full max-w-5xl text-6xl font-bold tracking-tight text-white drop-shadow"
                >
                    {@html sanitizeRichText(questionName)}
                </div>
            </div>
        {/if}
        {#if questionAnswer}
            <div
                class="flex h-[10vh] min-h-14 max-h-24 w-full items-center justify-center overflow-hidden"
            >
                <p
                    use:fitText={48}
                    class="w-full max-w-5xl text-5xl font-bold text-yellow-200 drop-shadow"
                >
                    Answer: {questionAnswer}
                </p>
            </div>
        {/if}
    </div>

    <div
        class="relative z-10 flex min-h-0 flex-1 items-center justify-center px-10 py-6"
    >
        {#if displayImage}
            <div class="flex h-full min-h-0 w-full items-center gap-6">
                <div
                    class="flex h-full min-h-0 min-w-0 flex-[2] items-center justify-center"
                >
                    <img
                        src={apiService.getImageUrl(displayImage)}
                        alt="Intermission visual"
                        class="h-full w-full object-contain drop-shadow-2xl"
                    />
                </div>
                <div
                    class="flex h-full min-h-0 min-w-0 flex-1 items-center justify-center px-4"
                >
                    <div
                        class="flex h-full min-h-0 w-[80%] max-w-full items-center justify-center overflow-y-auto"
                    >
                        <Leaderboard
                            finish={true}
                            leaderboard={$leaderboard}
                            fit={false}
                            limit={5}
                        />
                    </div>
                </div>
            </div>
        {:else}
            <div
                class="flex h-full min-h-0 w-[28rem] max-w-full items-center justify-center overflow-y-auto"
            >
                <Leaderboard
                    finish={true}
                    leaderboard={$leaderboard}
                    fit={false}
                    limit={5}
                />
            </div>
        {/if}
    </div>
</div>

<style>
    @keyframes spin-slow {
        from {
            transform: rotate(0deg);
        }
        to {
            transform: rotate(360deg);
        }
    }
    .animate-spin-slow {
        animation: spin-slow 8s linear infinite;
    }
</style>
