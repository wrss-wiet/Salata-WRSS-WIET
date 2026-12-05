// PostHog (analityka Timeful) jest wyłączony w Sałacie.
// Zamiast prawdziwego klienta podstawiamy atrapę: każde wywołanie
// this.$posthog.capture(...), identify(...) itd. po prostu nic nie robi,
// więc reszta kodu z upstreamu działa bez zmian.
const noop = () => undefined
const posthogStub = new Proxy(
  {},
  {
    get: () => noop,
  }
)

export default {
  install(Vue) {
    Vue.prototype.$posthog = posthogStub
  },
}
