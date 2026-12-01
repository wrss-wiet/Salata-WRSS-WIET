<template>
  <div class="mx-auto tw-w-full md:tw-w-2/3 lg:tw-w-1/2 tw-px-5 tw-pt-10">
    <h2 class="tw-mb-2.5 tw-text-xl tw-font-semibold">Ustawienia plików cookie</h2>
    <div class="tw-mb-5 tw-flex tw-flex-col tw-gap-6">
      <div class="tw-rounded-lg tw-border tw-bg-white tw-p-5">
        <v-checkbox v-model="preferences.necessary" disabled>
          <template v-slot:label>
            <div>
              <strong class="tw-text-gray-800 tw-text-base tw-font-semibold">
                Niezbędne pliki cookie
              </strong>
            </div>
          </template>
        </v-checkbox>
        <div
          class="tw-text-gray-600 tw-mt-4 tw-pl-0 tw-text-sm tw-leading-relaxed md:tw-mt-0 md:tw-pl-8"
        >
          <p>
            Te pliki cookie są niezbędne do prawidłowego działania serwisu.
            Umożliwiają podstawowe funkcje, takie jak nawigacja, logowanie
            i wysyłanie formularzy.
          </p>
        </div>
      </div>

      <div class="tw-rounded-lg tw-border tw-bg-white tw-p-5">
        <v-checkbox v-model="preferences.analytics">
          <template v-slot:label>
            <div>
              <strong class="tw-text-gray-800 tw-text-base tw-font-semibold">
                Analityczne pliki cookie
              </strong>
            </div>
          </template>
        </v-checkbox>
        <div
          class="tw-text-gray-600 tw-mt-4 tw-pl-0 tw-text-sm tw-leading-relaxed md:tw-mt-0 md:tw-pl-8"
        >
          <p>
            <strong>Używane usługi:</strong> PostHog Analytics, Google Analytics
            (przez Google Tag Manager)
          </p>
          <p>
            Te pliki cookie pomagają nam zrozumieć, jak użytkownicy korzystają
            z serwisu, zbierając anonimowe informacje. Dzięki temu możemy
            poprawiać jego działanie i wygodę użytkowania.
          </p>
        </div>
      </div>

      <div class="tw-rounded-lg tw-border tw-bg-white tw-p-5">
        <div>
          <v-checkbox v-model="preferences.advertising">
            <template v-slot:label>
              <div>
                <strong class="tw-text-gray-800 tw-text-base tw-font-semibold">
                  Reklamowe pliki cookie
                </strong>
              </div>
            </template>
          </v-checkbox>
        </div>
        <div
          class="tw-text-gray-600 tw-mt-4 tw-pl-0 tw-text-sm tw-leading-relaxed md:tw-mt-0 md:tw-pl-8"
        >
          <p><strong>Używane usługi:</strong> Google AdSense</p>
          <p>
            Te pliki cookie służą do dopasowania reklam do Twoich zainteresowań.
            Mogą być ustawiane przez naszych partnerów reklamowych, aby tworzyć
            profil Twoich zainteresowań i wyświetlać dopasowane reklamy na innych
            stronach.
          </p>
        </div>
      </div>
    </div>

    <div class="tw-flex tw-flex-wrap tw-gap-2">
      <button
        @click="savePreferences"
        class="tw-rounded-md tw-bg-blue tw-px-4 tw-py-2 tw-text-sm tw-font-medium tw-text-white hover:tw-bg-light-blue"
      >
        Zapisz ustawienia
      </button>
      <button
        @click="acceptAll"
        class="tw-rounded-md tw-bg-green tw-px-4 tw-py-2 tw-text-sm tw-font-medium tw-text-white hover:tw-bg-dark-green"
      >
        Akceptuj wszystkie
      </button>
      <button
        @click="rejectAll"
        class="tw-rounded-md tw-px-4 tw-py-2 tw-text-sm tw-font-medium tw-text-white tw-bg-very-dark-gray"
      >
        Odrzuć wszystkie (oprócz niezbędnych)
      </button>
    </div>
  </div>
</template>

<script>
import { getCookieConsent, setCookieConsent } from "@/utils/cookie_utils"

export default {
  name: "CookieSettings",
  data() {
    return {
      preferences: {
        necessary: true,
        analytics: true,
        advertising: true,
      },
    }
  },
  mounted() {
    this.loadCurrentSettings()
  },
  methods: {
    loadCurrentSettings() {
      const consent = getCookieConsent()
      if (consent) {
        this.preferences = { ...consent.preferences }
      }
    },

    savePreferences() {
      this.saveConsent()
    },

    acceptAll() {
      this.preferences = {
        necessary: true,
        analytics: true,
        advertising: true,
      }
      this.saveConsent()
    },

    rejectAll() {
      this.preferences = {
        necessary: true,
        analytics: false,
        advertising: false,
      }
      this.saveConsent()
    },
    saveConsent() {
      setCookieConsent(this.preferences)
      window.location.reload()
    },
  },
}
</script>
