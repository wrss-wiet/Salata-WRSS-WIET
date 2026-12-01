import posthog from "posthog-js"
import { getCookieConsent } from "@/utils/cookie_utils"

export default {
  install(Vue, options) {
    Vue.prototype.$posthog = posthog.init(process.env.VUE_APP_POSTHOG_API_KEY, {
      api_host: "",
      capture_pageview: false,
      autocapture: false,
    })
  },
}
