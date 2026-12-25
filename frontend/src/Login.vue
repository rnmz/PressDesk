<script setup lang="ts">
import { t } from "./i18n";
import LanguagePicker from "./LanguagePicker.vue";

import { ref, onMounted } from "vue";
import { ArrowRight, Eye, EyeOff, Newspaper } from "@lucide/vue";
import { api, message } from "./api";
const email = ref(""),
  password = ref(""),
  name = ref(""),
  code = ref(""),
  error = ref("");
const busy = ref(false),
  setup = ref(false),
  shown = ref(false),
  loaded = ref(false);
async function load() {
  error.value = "";
  try {
    setup.value = (await api.setup()).required;
    loaded.value = true;
  } catch (e) {
    error.value = message(e);
  }
}
onMounted(load);
async function submit() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const auth = { email: email.value.trim(), password: password.value };
    if (setup.value) {
      await api.initialize({ ...auth, name: name.value, code: code.value });
      setup.value = false;
      code.value = "";
    }
    await api.login(auth);
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="login">
    <aside>
      <div class="brand"><Newspaper />PressDesk</div>
      <div class="cover">
        <div class="edition">{{ t("auth.editorial") }} <span>№ 01</span></div>
        <strong>{{ t("auth.bulletin") }}</strong>
        <div class="sky">
          <svg viewBox="0 0 400 155" preserveAspectRatio="xMidYMax slice">
            <circle cx="280" cy="61" r="44" fill="#ec784e" />
            <path
              fill="#749992"
              d="M0 85H28V60H85V101H111V77H170V90H222V45H240V18H245V45H265V90H315V73H350V97H400V155H0Z"
            />
            <path
              fill="#163836"
              d="M0 119L30 94L61 119V133H81V31L88 26V9H91V26L99 31V121H122V94L153 66L184 94V130H212V104H273V117H296V82H304V72H327V82H335V128H367V64H381V45H385V64H400V155H0Z"
            />
            <path
              stroke="#f4e9cf"
              stroke-width="5"
              stroke-dasharray="4 7"
              d="M131 104h47m-47 10h47m-47 10h47m125-30h27m-27 10h27M220 118h44"
            />
          </svg>
        </div>
        <div class="columns"></div>
      </div>
      <div class="caption">{{ t("auth.publication_management_system") }}</div>
    </aside>
    <main>
      <LanguagePicker />
      <form @submit.prevent="submit">
        <small
          >PRESSDESK /
          {{ setup ? t("auth.setup") : t("auth.editorial") }}</small
        >
        <h1>
          {{
            setup ? t("auth.first_administrator") : t("audit.action.auth_login")
          }}
        </h1>
        <p>
          {{
            setup
              ? t("auth.enter_the_setup_code_and_your")
              : t("auth.sign_in_to_the_editorial_workspace")
          }}
        </p>
        <details v-if="loaded" class="login-guidance">
          <summary>
            {{
              setup
                ? t("auth.where_do_i_find_the_setup")
                : t("auth.how_do_i_get_access")
            }}
          </summary>
          <p>
            {{
              setup
                ? t("auth.if_you_started_pressdesk_with_start")
                : t("auth.use_your_account_email_and_password")
            }}
          </p>
        </details>
        <template v-if="loaded">
          <label v-if="setup"
            >{{ t("auth.setup_code")
            }}<input required v-model="code" type="password" autocomplete="off"
          /></label>
          <label v-if="setup"
            >{{ t("common.full_name")
            }}<input required maxlength="80" v-model="name" autocomplete="name"
          /></label>
          <label
            >{{ t("common.email")
            }}<input
              type="email"
              required
              v-model="email"
              autocomplete="username"
              placeholder="name@example.ru"
          /></label>
          <label
            >{{ t("common.password") }}
            <div class="field">
              <input
                required
                :minlength="setup ? 12 : 1"
                v-model="password"
                :autocomplete="setup ? 'new-password' : 'current-password'"
                :type="shown ? 'text' : 'password'"
                :placeholder="
                  setup
                    ? t('common.at_least_12_characters')
                    : t('auth.enter_password')
                "
              /><button
                type="button"
                class="icon"
                :aria-label="
                  shown ? t('auth.hide_password') : t('auth.show_password')
                "
                @click="shown = !shown"
              >
                <component :is="shown ? EyeOff : Eye" />
              </button></div
          ></label>
          <button class="primary" :disabled="busy">
            {{
              busy
                ? t("common.please_wait")
                : setup
                  ? t("auth.create_administrator")
                  : t("auth.sign_in")
            }}<ArrowRight />
          </button>
        </template>
        <p v-if="error" role="alert">{{ error }}</p>
        <button v-if="error && !loaded" type="button" @click="load">
          {{ t("common.retry") }}
        </button>
      </form>
      <RouterLink class="login-help" to="/help">{{
        t("auth.getting_started")
      }}</RouterLink>
    </main>
  </div>
</template>
