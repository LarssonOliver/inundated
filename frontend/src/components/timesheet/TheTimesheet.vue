<template>
  <div class="container">
    <div class="new-timespan-container">
      <TagListEmbedded v-model="tagIds" :create-owners="['task', 'project']" />
      <div class="right-side">
        <TimespanEdit @submit="createTimespan" v-model="timespan" />
        <button class="btn-info btn-add" @click="createTimespan">Add</button>
      </div>
    </div>
    <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
    <div v-for="(timespan, index) in timespans" :key="timespan.id">
      <div v-if="timespan.isNewDay">
        <p class="date-divider">{{ formatFullDate(timespan.startTime, dateFormat) }}</p>
        <hr class="item-divider" />
      </div>
      <TimesheetItem v-model="timespans[index]" @update:model-value="updateTimespan" />
      <hr class="item-divider" v-if="index < timespans.length - 1" />
    </div>
    <div ref="sentinelElement" style="height: 1px; visibility: hidden"></div>
    <div v-if="timespansStore.isLoading">
      <hr class="item-divider" />
      <div v-for="index in 50" :key="index">
        <div style="padding-left: 0.5em; display: flex">
          <SkeletonLoader variant="rectangular" height="2.5em" width="156px" />
          <div style="margin-left: auto; display: flex; margin-right: 0.5em">
            <SkeletonLoader variant="rectangular" height="2.5em" width="267px" />
            <SkeletonLoader
              variant="rectangular"
              height="2.5em"
              width="64px"
              style="margin-left: 1em"
            />
            <span style="width: 1em; display: flex; justify-content: center; align-items: center">
              -
            </span>
            <SkeletonLoader variant="rectangular" height="2.5em" width="64px" />
            <SkeletonLoader
              variant="rectangular"
              height="2.5em"
              width="153px"
              style="margin-left: 1em"
            />
            <SkeletonLoader variant="rectangular" height="2.5em" width="52px" />
          </div>
        </div>
        <hr class="item-divider" v-if="index < 50" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import TimesheetItem from "@/components/timesheet/TimesheetItem.vue";
import { newTimespanWithDefaults } from "@/helpers/timespan";
import { formatFullDate } from "@/helpers/dates";
import { useTimespansStore } from "@/stores/timespans";
import { useSettingsStore } from "@/stores/settings";
import { computed, ref, onMounted } from "vue";
import { useInfiniteScroll } from "@/composables/useInfiniteScroll";
import SkeletonLoader from "@/components/SkeletonLoader.vue";
import TagListEmbedded from "@/components/tags/TagListEmbedded.vue";
import type { Timespan } from "@/model";

const timespansStore = useTimespansStore();
const settingsStore = useSettingsStore();
const dateFormat = computed(() => settingsStore.settings?.dateFormat ?? "iso");
const timespan = ref(newTimespanWithDefaults());
const tagIds = ref<Set<string>>(new Set<string>());
const sentinelElement = ref<HTMLElement>();
const errorMessage = ref("");

const pageSize = 50;

useInfiniteScroll(timespansStore, sentinelElement, pageSize);

onMounted(async () => {
  await timespansStore.fetchPage(pageSize, 0);
});

const timespans = computed(() => {
  const sorted = [...timespansStore.timespans].sort(
    (a, b) => b.startTime.getTime() - a.startTime.getTime(),
  );
  return sorted.map((t, index) => {
    const prev = sorted[index - 1];
    const isNewDay = prev ? t.startTime.toDateString() !== prev.startTime.toDateString() : true;
    return { ...t, isNewDay };
  });
});

async function createTimespan() {
  errorMessage.value = "";
  try {
    await timespansStore.createTimespan({ ...timespan.value, tagIds: new Set(tagIds.value) });
  } catch {
    errorMessage.value = "Couldn't add the entry.";
    return;
  }
  const timeDiffMs = timespan.value.endTime.getTime() - timespan.value.startTime.getTime();
  const newStartTime = new Date(timespan.value.endTime.getTime());
  const newEndTime = new Date(newStartTime.getTime() + timeDiffMs);
  timespan.value = {
    ...timespan.value,
    name: "",
    startTime: newStartTime,
    endTime: newEndTime,
  };
}

async function updateTimespan(updated: Timespan) {
  errorMessage.value = "";
  try {
    await timespansStore.updateTimespan(updated);
  } catch {
    errorMessage.value = "Couldn't save the entry.";
  }
}
</script>

<style scoped>
.container {
  width: 100%;
  min-height: 100px;
}

.new-timespan-container {
  padding: 0.75em;
  padding-left: 0.5em;
  margin-bottom: 1em;
  background-color: var(--nord0);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-sm);
  display: flex;
}

.right-side {
  display: flex;
  align-items: center;
  margin-left: auto;
}

.item-divider {
  margin: 0.1em 0.5em;
}

.btn-add {
  margin-left: 1em;
  width: 6em;
}

.error {
  color: var(--nord11);
  margin: 0 0.5em 1em;
}

.date-divider {
  text-align: center;
  margin: 0.5em 0;
  color: var(--nord3);
  font-weight: 600;
  font-size: 0.9em;
}
</style>
