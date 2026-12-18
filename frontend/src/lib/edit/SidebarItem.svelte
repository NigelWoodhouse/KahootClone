<script lang="ts">
    import { createEventDispatcher } from "svelte";
    import type { QuizQuestion } from "../../model/quiz";
    import { richTextToPlainText } from "../richText";

    export let question: QuizQuestion;
    export let selectedQuestion: QuizQuestion | null;
    export let index: number;
    export let total: number;

    const dispatch = createEventDispatcher<{ moveUp: void; moveDown: void }>();

    function onClick() {
        selectedQuestion = question;
    }

    $: isSelected = selectedQuestion?.id == question.id;
    $: borderColor = isSelected ? "border-gray-500 ring-1 ring-gray-400" : "";
    $: questionLabel = richTextToPlainText(question.name);
</script>

<div
    class="flex w-full min-w-0 items-center gap-1 rounded-md border bg-white p-1.5 transition-colors hover:bg-gray-50 {borderColor}"
>
    <button
        type="button"
        class="min-w-0 flex-1 truncate rounded px-1 py-0.5 text-left"
        on:click={onClick}
    >
        <span class="mr-1 text-xs font-semibold text-gray-400">{index + 1}.</span>{questionLabel || "Untitled Question"}
    </button>

    <div class="flex shrink-0 flex-col gap-0.5">
        <button
            type="button"
            class="rounded p-0.5 text-gray-500 transition-colors hover:bg-gray-200 hover:text-gray-800 disabled:cursor-not-allowed disabled:opacity-30 disabled:hover:bg-transparent"
            disabled={index === 0}
            aria-label="Move question up"
            title="Move up"
            on:click={() => dispatch("moveUp")}
        >
            <svg class="h-3.5 w-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
        </button>
        <button
            type="button"
            class="rounded p-0.5 text-gray-500 transition-colors hover:bg-gray-200 hover:text-gray-800 disabled:cursor-not-allowed disabled:opacity-30 disabled:hover:bg-transparent"
            disabled={index === total - 1}
            aria-label="Move question down"
            title="Move down"
            on:click={() => dispatch("moveDown")}
        >
            <svg class="h-3.5 w-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
        </button>
    </div>
</div>

