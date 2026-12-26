<script lang="ts">
    import { createDefaultQuestion, type QuizQuestion } from "../../model/quiz";
    import Button from "../Button.svelte";
    import SidebarItem from "./SidebarItem.svelte";

    export let questions: QuizQuestion[];
    export let selectedQuestion: QuizQuestion | null;

    function addNew() {
        questions = [...questions, createDefaultQuestion()];
    }

    function moveQuestion(index: number, delta: -1 | 1) {
        const targetIndex = index + delta;
        if (targetIndex < 0 || targetIndex >= questions.length) return;

        const updated = [...questions];
        const [moved] = updated.splice(index, 1);
        updated.splice(targetIndex, 0, moved);
        questions = updated;
    }
</script>

<div class="page-background h-full min-h-0 w-full min-w-0 overflow-y-auto p-2">
    <div class="flex flex-col gap-1.5">
        {#each questions as question, index (question.id)}
            <SidebarItem
                {question}
                {index}
                total={questions.length}
                bind:selectedQuestion
                on:moveUp={() => moveQuestion(index, -1)}
                on:moveDown={() => moveQuestion(index, 1)}
            />
        {/each}
        <div class="mt-1 flex w-full items-center justify-center">
            <Button on:click={addNew}>Add new</Button>
        </div>
    </div>
</div>
