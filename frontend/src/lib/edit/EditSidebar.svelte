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

<div class="page-background flex min-h-screen w-full min-w-0 flex-col gap-1.5 overflow-hidden p-2">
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
