<template>
  <!-- Sałata nie używa analityki ani reklam, więc baner tylko informuje o niezbędnych plikach cookie -->
  <div
    v-if="showBanner"
    class="tw-fixed tw-bottom-5 tw-right-5 tw-z-50 tw-w-80 tw-max-w-[calc(100vw-40px)] tw-rounded-xl tw-bg-white tw-shadow-2xl max-[480px]:tw-bottom-2.5 max-[480px]:tw-left-2.5 max-[480px]:tw-w-[calc(100vw-20px)] max-[480px]:tw-max-w-none"
  >
    <div
      class="tw-flex tw-items-center tw-justify-between tw-px-4 tw-pt-4 tw-font-medium"
    >
      <h3>Pliki cookie</h3>
      <button
        @click="accept"
        aria-label="Zamknij"
        class="tw-text-gray-400 hover:tw-bg-gray-100 hover:tw-text-gray-700 tw-flex tw-h-6 tw-w-6 tw-cursor-pointer tw-items-center tw-justify-center tw-rounded tw-border-0 tw-bg-transparent tw-p-0 tw-text-xl tw-transition-all tw-duration-200"
      >
        &times;
      </button>
    </div>

    <p
      class="tw-text-gray-600 tw-m-0 tw-px-4 tw-py-2 tw-text-xs tw-leading-tight"
    >
      Sałata używa tylko niezbędnych plików cookie, np. do utrzymania
      logowania. Nie używamy plików cookie analitycznych ani reklamowych.
      <router-link :to="{ name: 'cookie-settings' }" class="tw-underline"
        >Szczegóły</router-link
      >
    </p>

    <div class="tw-px-4 tw-py-3">
      <button
        @click="accept"
        class="tw-w-full tw-cursor-pointer tw-rounded-md tw-bg-green tw-px-3 tw-py-2 tw-text-xs tw-font-medium tw-text-white"
      >
        Rozumiem
      </button>
    </div>
  </div>
</template>

<script>
import { getCookieConsent, setCookieConsent } from "@/utils/cookie_utils"

export default {
  name: "CookieConsent",
  data() {
    return {
      showBanner: false,
    }
  },
  created() {
    this.showBanner = getCookieConsent() === null
  },
  methods: {
    accept() {
      setCookieConsent({ analytics: false, advertising: false })
      this.showBanner = false
    },
  },
}
</script>
