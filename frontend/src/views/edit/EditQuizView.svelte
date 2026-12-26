<script lang="ts">
    import Button from "../../lib/Button.svelte";
    import EditQuestion from "../../lib/edit/EditQuestion.svelte";
    import EditSidebar from "../../lib/edit/EditSidebar.svelte";
    import type { Quiz, QuizQuestion } from "../../model/quiz";
    import { apiService } from "../../service/api";
    import { createEventDispatcher } from 'svelte';
    import { sanitizeRichText } from "../../lib/richText";

    export let params: Record<string, string>;
    const dispatch = createEventDispatcher();

    let quiz: Quiz | null;
    let selectedQuestion: QuizQuestion | null = null;

    function onQuestionDelete() {
        if (quiz == null) return;
        quiz.questions = quiz.questions.filter(
            (q) => q.id != selectedQuestion?.id,
        );

        selectedQuestion = null;
    }

        function onBack() {
            window.history.back();
        }

    (async function () {
        quiz = await apiService.getQuizById(params["quizId"]);
        quiz?.questions.forEach((question) => {
            question.name = sanitizeRichText(question.name);
        });
        if (quiz && quiz.questions && quiz.questions.length > 0) {
            selectedQuestion = quiz.questions[0];
        }
    })();
    
    let isSaving = false;
    let saveSuccess = false;

    async function save() {
        if (quiz == null) return;
        isSaving = true;
        try {
            await apiService.saveQuiz(quiz.id, quiz);
            saveSuccess = true;
            setTimeout(() => {
                saveSuccess = false;
            }, 2500);
        } finally {
            isSaving = false;
        }
    }
</script>

{#if quiz != null}
    <div class="page-background flex h-screen w-full flex-col overflow-hidden">
        <div class="page-background flex w-full shrink-0 items-center justify-end border-b p-2">
            <div class="flex items-center gap-2">
                {#if saveSuccess}
                    <span class="text-xs text-emerald-600 font-semibold flex items-center gap-1">
                        <svg class="w-4 h-4 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" /></svg>
                        Saved to MongoDB!
                    </span>
                {/if}
                <input
                    type="text"
                    class="border rounded px-2 py-1 text-sm bg-white"
                    placeholder="Quiz name"
                    bind:value={quiz.name}
                />
                <Button on:click={save}>{isSaving ? "Saving..." : "Save"}</Button>
                <Button on:click={onBack}>{"Back"}</Button>
            </div>
        </div>
        <div class="grid min-h-0 w-full flex-1 grid-cols-[25%_minmax(0,1fr)]">
            <EditSidebar bind:questions={quiz.questions} bind:selectedQuestion />
            {#if selectedQuestion != null}
                <div class="h-full min-h-0 overflow-y-auto">
                    <EditQuestion
                        on:delete={onQuestionDelete}
                        on:change={() => quiz = quiz}
                        bind:selectedQuestion
                    />
                </div>
            {/if}
        </div>
    </div>
{:else}
    Quiz not found.
{/if}
