import { beforeEach, expect, test, vi } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { createPinia, setActivePinia } from "pinia";
import type { Project } from "@/model";

vi.mock("vue-chartjs", () => ({ Bar: { template: "<div />" } }));
vi.mock("@vuepic/vue-datepicker", () => ({ VueDatePicker: { template: "<div />" } }));
vi.mock("@/stores/projects", () => ({
  useProjectsStore: () => ({
    fetchProjectStats: vi.fn().mockResolvedValue({
      projectId: "p1",
      metric: "time_spent",
      interval: "",
      granularity: "P1D",
      unit: "hours",
      series: [],
    }),
  }),
}));

import ProjectStats from "./ProjectStats.vue";

const project: Project = {
  id: "p1",
  name: "Website",
  color: "#88c0d0",
  tagIds: new Set(),
  archived: false,
  flexEnabled: true,
  flexDepositTagId: "d1",
  flexWithdrawalTagId: "w1",
  flexBalanceMs: -7200000,
};

beforeEach(() => {
  setActivePinia(createPinia());
});

async function mountStats(overrides: Partial<Project>) {
  const wrapper = mount(ProjectStats, { props: { project: { ...project, ...overrides } } });
  await flushPromises();
  return wrapper;
}

test("shows a negative flex balance with a minus sign", async () => {
  const wrapper = await mountStats({});

  expect(wrapper.text()).toContain("Flex balance (all time)");
  expect(wrapper.text()).toContain("−2h");
  expect(wrapper.text()).not.toContain("−−");
});

test("shows a positive flex balance with a plus sign", async () => {
  const wrapper = await mountStats({ flexBalanceMs: 5400000 });

  expect(wrapper.text()).toContain("+1h 30m");
});

test("shows no sign on a balance too small to show", async () => {
  const wrapper = await mountStats({ flexBalanceMs: -500 });

  expect(wrapper.findAll(".stat-tile-value")[1].text()).toBe("0s");
});

test("shows a dash rather than zero while the balance is unknown", async () => {
  const wrapper = await mountStats({ flexBalanceMs: undefined });

  expect(wrapper.findAll(".stat-tile-value")[1].text()).toBe("–");
  expect(wrapper.text()).toContain("–");
});

test("keeps showing the flex balance after flex is turned off", async () => {
  const wrapper = await mountStats({ flexEnabled: false });

  expect(wrapper.text()).toContain("Flex balance (all time)");
  expect(wrapper.text()).toContain("−2h");
});

test("shows no flex balance for a project without flex tags", async () => {
  const wrapper = await mountStats({
    flexEnabled: false,
    flexDepositTagId: undefined,
    flexWithdrawalTagId: undefined,
  });

  expect(wrapper.text()).not.toContain("Flex balance");
});
