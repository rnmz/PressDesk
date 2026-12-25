import { t } from "../i18n";
import type { Schema } from "../api";

type OrderStatus = Schema["OrderCard"]["status"];
type AppearanceStatus = Schema["OrderIssue"]["status"];
export const orderStatus = (s: OrderStatus) =>
  ({
    draft: t("common.draft"),
    awaiting_confirmation: t("common.awaiting_confirmation"),
    confirmed: t("common.confirmed"),
    in_progress: t("common.in_progress"),
    completed: t("common.completed"),
    cancelled: t("common.cancelled"),
  })[s];
export const appearanceStatus = (s: AppearanceStatus) =>
  ({
    planned: t("common.planned_2"),
    prepared: t("common.prepared"),
    placed: t("common.placed_on_page"),
    proofed: t("common.proofed"),
    cancelled: t("workflow.cancelled"),
    moved: t("workflow.moved"),
    published: t("workflow.published"),
  })[s];
export const orderAction = (s: OrderStatus) =>
  ({
    draft: "",
    awaiting_confirmation: t("workflow.submit_for_confirmation"),
    confirmed: t("workflow.confirm_order"),
    in_progress: t("workflow.start_work"),
    completed: t("workflow.complete_order"),
    cancelled: t("workflow.cancel_order"),
  })[s];
export const orderEffect = (s: OrderStatus) =>
  ({
    draft: "",
    awaiting_confirmation: t("workflow.the_order_will_be_submitted_for"),
    confirmed: t("workflow.the_order_will_be_confirmed_its"),
    in_progress: t("workflow.work_will_begin_on_the_order"),
    completed: t("workflow.the_order_will_be_marked_complete"),
    cancelled: t("workflow.the_order_and_all_its_unpublished"),
  })[s];
export const appearanceAction = (s: AppearanceStatus) =>
  ({
    planned: t("workflow.mark_materials_ready"),
    prepared: t("workflow.mark_as_laid_out"),
    placed: t("workflow.mark_as_checked"),
    proofed: t("workflow.confirm_publication"),
    cancelled: "",
    moved: "",
    published: "",
  })[s];
export const appearanceEffect = (s: AppearanceStatus) =>
  ({
    planned: t("workflow.use_this_status_when_the_advertisement"),
    prepared: t("workflow.use_this_status_after_placing_the"),
    placed: t("workflow.use_this_status_after_checking_the"),
    proofed: t("workflow.confirm_that_the_advertisement_actually_appeared"),
    cancelled: t("workflow.only_this_placement_in_the_selected"),
    moved: "",
    published: "",
  })[s];
export const appearanceHint = (s: AppearanceStatus) =>
  ({
    planned: t("workflow.the_advertisement_is_scheduled_for_this"),
    prepared: t("workflow.materials_are_ready_the_next_step"),
    placed: t("workflow.the_advertisement_is_marked_as_laid"),
    proofed: t("workflow.the_placement_is_checked_confirm_publication"),
    published: t("workflow.actual_publication_has_been_confirmed"),
    cancelled: t("workflow.the_placement_was_cancelled"),
    moved: t("workflow.the_placement_was_moved"),
  })[s];
export const nextAppearance = (
  s: AppearanceStatus,
): AppearanceStatus | undefined =>
  (
    ({
      planned: "prepared",
      prepared: "placed",
      placed: "proofed",
      proofed: "published",
    }) as Partial<Record<AppearanceStatus, AppearanceStatus>>
  )[s];
