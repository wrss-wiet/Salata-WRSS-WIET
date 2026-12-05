import Vue from "vue"
import Vuetify from "vuetify/lib"
import pl from "vuetify/lib/locale/pl"
import tailwind from "../../tailwind.config"

Vue.use(Vuetify)

export default new Vuetify({
  lang: {
    locales: { pl },
    current: "pl",
  },
  theme: {
    themes: {
      light: {
        primary: tailwind.theme.colors.green,
        error: tailwind.theme.colors.red,
      },
    },
  },
  breakpoint: {
    thresholds: {
      xs: 640,
      sm: 768,
      md: 1024,
      lg: 1280,
    },
    scrollBarWidth: 0,
  },
})
