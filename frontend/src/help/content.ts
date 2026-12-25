import { t } from "../i18n";

export type Topic = {
  id: string;
  title: string;
  intro: string;
  steps: string[];
  note?: string;
  route?: string;
  permissions?: string[];
};

export const topics: Topic[] = [
  {
    id: "start",
    title: t("help.start.title"),
    intro: t("help.start.intro"),
    steps: [
      t("help.start.step1"),
      t("help.start.step2"),
      t("help.start.step3"),
      t("help.start.step4"),
      t("help.start.step5"),
    ],
    note: t("help.start.note"),
  },
  {
    id: "publications",
    title: t("help.publications.title"),
    intro: t("help.publications.intro"),
    steps: [
      t("help.publications.step1"),
      t("help.publications.step2"),
      t("help.publications.step3"),
    ],
    note: t("help.publications.note"),
    route: "/publications",
    permissions: ["publications.read", "publications.manage"],
  },
  {
    id: "issues",
    title: t("help.issues.title"),
    intro: t("help.issues.intro"),
    steps: [
      t("help.issues.step1"),
      t("help.issues.step2"),
      t("help.issues.step3"),
      t("help.issues.step4"),
    ],
    note: t("help.issues.note"),
    route: "/issues",
    permissions: ["publications.read", "publications.manage", "issues.manage"],
  },
  {
    id: "catalog",
    title: t("help.catalog.title"),
    intro: t("help.catalog.intro"),
    steps: [
      t("help.catalog.step1"),
      t("help.catalog.step2"),
      t("help.catalog.step3"),
    ],
    note: t("help.catalog.note"),
    route: "/catalog",
    permissions: ["catalog.read", "blocks.manage", "tariffs.manage"],
  },
  {
    id: "customers",
    title: t("help.customers.title"),
    intro: t("help.customers.intro"),
    steps: [
      t("help.customers.step1"),
      t("help.customers.step2"),
      t("help.customers.step3"),
      t("help.customers.step4"),
    ],
    route: "/customers",
    permissions: ["customers.read", "customers.manage"],
  },
  {
    id: "orders",
    title: t("help.orders.title"),
    intro: t("help.orders.intro"),
    steps: [
      t("help.orders.step1"),
      t("help.orders.step2"),
      t("help.orders.step3"),
      t("help.orders.step4"),
      t("help.orders.step5"),
      t("help.orders.step6"),
    ],
    note: t("help.orders.note"),
    route: "/orders",
    permissions: ["orders.read", "orders.manage"],
  },
  {
    id: "payments",
    title: t("help.payments.title"),
    intro: t("help.payments.intro"),
    steps: [
      t("help.payments.step1"),
      t("help.payments.step2"),
      t("help.payments.step3"),
      t("help.payments.step4"),
    ],
    note: t("help.payments.note"),
    route: "/payments",
    permissions: ["payments.read", "payments.manage"],
  },
  {
    id: "access",
    title: t("help.access.title"),
    intro: t("help.access.intro"),
    steps: [
      t("help.access.step1"),
      t("help.access.step2"),
      t("help.access.step3"),
    ],
    note: t("help.access.note"),
    route: "/roles",
    permissions: ["roles.manage"],
  },
  {
    id: "troubleshooting",
    title: t("help.troubleshooting.title"),
    intro: t("help.troubleshooting.intro"),
    steps: [
      t("help.troubleshooting.step1"),
      t("help.troubleshooting.step2"),
      t("help.troubleshooting.step3"),
      t("help.troubleshooting.step4"),
      t("help.troubleshooting.step5"),
    ],
  },
];
