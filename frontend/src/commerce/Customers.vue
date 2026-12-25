<script setup lang="ts">
import { t } from "../i18n";

import { ref, watch } from "vue";
import {
  Building2,
  UserRound,
  Plus,
  ChevronRight,
  Search,
  RefreshCw,
  ContactRound,
} from "@lucide/vue";
import { can } from "../api";
import { commerce, useList, type Customer } from "./service";
import CustomerEditor from "./CustomerEditor.vue";
const kind = ref(""),
  state = ref("active"),
  search = ref(""),
  q = ref(""),
  notice = ref("");
const editing = ref<Customer | null>();
const { rows, next, busy, error, load } = useList((cursor) =>
  commerce.customers({
    kind: kind.value,
    state: state.value,
    q: q.value,
    cursor,
  }),
);
watch([kind, state, q], () => load(), { immediate: true });
function find() {
  notice.value = "";
  if (q.value === search.value.trim()) load();
  else q.value = search.value.trim();
}
function saved(c: Customer) {
  editing.value = undefined;
  notice.value =
    c.name + (c.active ? t("customers.customer_saved") : t("common.archived"));
  search.value = "";
  q.value = "";
  kind.value = "";
  state.value = c.active ? "active" : "inactive";
  load();
}
</script>
<template>
  <article class="commerce">
    <div class="heading">
      <div>
        <h1>{{ t("common.customers") }}</h1>
        <p>
          {{ t("customers.customer_contact_details_are_stored_here") }}
        </p>
      </div>
      <button
        class="primary"
        v-if="can('customers.manage')"
        @click="editing = null"
      >
        <Plus />{{ t("customers.add_customer") }}
      </button>
    </div>
    <div class="tools">
      <form class="field" @submit.prevent="find">
        <input
          type="search"
          v-model="search"
          :aria-label="t('customers.search_customers')"
          :placeholder="t('customers.name_phone_email_tax_id_or')"
          @search="find"
        /><button><Search />{{ t("common.find") }}</button>
      </form>
      <select :aria-label="t('customers.customer_type')" v-model="kind">
        <option value="">{{ t("customers.all_customers") }}</option>
        <option value="person">{{ t("customers.individuals") }}</option>
        <option value="organization">{{ t("customers.organizations") }}</option>
      </select>
      <select :aria-label="t('customers.customer_status')" v-model="state">
        <option value="active">{{ t("common.active_3") }}</option>
        <option value="inactive">{{ t("common.archive_2") }}</option>
        <option value="all">{{ t("common.all_statuses") }}</option>
      </select>
      <button class="icon" :aria-label="t('common.refresh')" @click="find">
        <RefreshCw />
      </button>
    </div>
    <p role="status" v-if="notice">{{ notice }}</p>
    <p role="alert" v-if="error">{{ error }}</p>
    <div class="sheet">
      <div class="empty" v-if="!rows.length && !busy && !error">
        <ContactRound />
        <h2>
          {{
            q || kind || state !== "active"
              ? t("customers.no_matches")
              : t("customers.no_active_customers_yet")
          }}
        </h2>
        <p v-if="q">{{ t("customers.search_for") }}{{ q }}»</p>
      </div>
      <button
        class="client-row"
        v-for="c in rows"
        :key="c.id"
        @click="editing = c"
      >
        <span class="paper"
          ><Building2 v-if="c.kind === 'organization'" /><UserRound v-else
        /></span>
        <div>
          <b>{{ c.name }}</b><span>{{
            c.legalName ||
            (c.kind === "organization"
              ? t("customers.organization")
              : t("customers.individual"))
          }}</span
          ><span v-if="c.taxId"
            >{{ t("customers.tax_id_2") }} {{ c.taxId }}</span
          >
        </div>
        <div>
          {{ c.phone }}<span>{{ c.email }}</span>
        </div>
        <div>
          <em v-if="!c.active" class="off">{{ t("common.archived_2") }}</em><em
            v-for="t in c.tags.slice(0, 3)"
            :key="t"
            >{{ t }}</em
          ><span v-if="c.tags.length > 3">+{{ c.tags.length - 3 }}</span>
        </div>
        <ChevronRight />
      </button>
      <p v-if="busy" class="center">{{ t("common.loading") }}</p>
      <button v-if="next && !busy" @click="load(true)">
        {{ t("common.show_more") }}
      </button>
    </div>
    <CustomerEditor
      v-if="editing !== undefined"
      :customer="editing"
      @close="editing = undefined"
      @saved="saved"
    />
  </article>
</template>
