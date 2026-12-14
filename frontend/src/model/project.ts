import type { SeriesPoint } from "./shared";

export interface Project {
  id: string;
  name: string;
  color: string;
  timeBudgetHours?: number;
  tagIds: Set<string>;
  /**
   * The project's own project tag ("@name"), set once the project exists.
   * Time spans and tasks carrying it count toward the project, as do those
   * reaching any of tagIds, which never include it.
   */
  tagId?: string;
  totalTimeMs?: number;
  /** The part of totalTimeMs logged on the project's tasks. */
  taskTimeMs?: number;
  /**
   * Whether the project has a flex account right now. The tag ids below stay
   * set after it is turned off, so its tagged time stays findable.
   */
  flexEnabled: boolean;
  /** The "+name" tag whose time counts as project time and adds to the balance. */
  flexDepositTagId?: string;
  /** The "-name" tag whose time takes from the balance and isn't project time. */
  flexWithdrawalTagId?: string;
  /** Deposit time minus withdrawal time, negative when more was withdrawn. */
  flexBalanceMs?: number;
  archived: boolean;
  /** When the project was archived, set while it is. */
  archivedAt?: Date;
}

export interface ProjectStats {
  projectId: string;
  metric: string;
  interval: string;
  granularity: string;
  unit: string;
  series: SeriesPoint[];
}
