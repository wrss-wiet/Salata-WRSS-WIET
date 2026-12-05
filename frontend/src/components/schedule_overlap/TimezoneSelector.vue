<!-- Shows the fixed timezone (Europe/Warsaw); users cannot change it -->
<template>
  <div
    class="tw-flex tw-items-center tw-justify-center"
    id="timezone-select-container"
  >
    <div :class="`tw-mr-2 tw-mt-px tw-whitespace-nowrap ${labelColor}`">
      {{ label }}
    </div>
    <!-- Strefa czasowa jest zablokowana na Europe/Warsaw: szare pole tylko do odczytu -->
    <!-- Uwaga: nie używać id="timezone-select" - ScheduleOverlap.vue ma globalny styl #timezone-select { width: 5px } -->
    <div
      id="timezone-display"
      class="tw-shrink-0 tw-cursor-not-allowed tw-select-none tw-whitespace-nowrap tw-rounded-md tw-border tw-border-solid tw-border-light-gray-stroke tw-bg-light-gray tw-px-3 tw-py-1.5 tw-text-sm tw-text-dark-gray"
      title="Strefa czasowa jest ustawiona na stałe"
    >
      {{ value.gmtString }} {{ value.label }}
    </div>
  </div>
</template>

<script>
import { allTimezones } from "@/constants"
import dayjs from "dayjs"
import utcPlugin from "dayjs/plugin/utc"
import timezonePlugin from "dayjs/plugin/timezone"
dayjs.extend(utcPlugin)
dayjs.extend(timezonePlugin)

const WARSAW_TIMEZONE = "Europe/Warsaw"

export default {
  name: "TimezoneSelector",

  props: {
    value: { type: Object, required: true },
    label: { type: String, default: "Strefa czasowa" },
    labelColor: { type: String, default: "" },
    referenceDate: { type: Date, default: null },
  },

  created() {
    // Zawsze Warszawa, niezależnie od strefy przeglądarki i wcześniejszych wyborów
    this.applyWarsaw()
  },

  data() {
    return {
    }
  },

  computed: {
    effectiveReferenceDate() {
      return this.referenceDate ?? new Date()
    },
    /** Returns an array of all supported timezones */
    timezones() {
      // ===============================================================================
      // Source: https://github.com/ndom91/react-timezone-select/blob/main/src/index.tsx
      // ===============================================================================

      const t = Object.entries(allTimezones)
        .map((zone) => {
          try {
            const min = dayjs(this.effectiveReferenceDate)
              .tz(zone[0])
              .utcOffset()
            const hr = `${(min / 60) ^ 0}:${
              min % 60 === 0 ? "00" : Math.abs(min % 60)
            }`
            const gmtString = `(GMT${hr.includes("-") ? hr : `+${hr}`})`
            const label = `${zone[1]}`

            return {
              value: zone[0],
              label: label,
              gmtString: gmtString,
              offset: min,
            }
          } catch (e) {
            console.error(e)
            return null
          }
        })
        .filter(Boolean)
        .sort((a, b) => a.offset - b.offset)
      return t
    },
  },

  methods: {
    /** Returns the timezone object for Europe/Warsaw at the reference date */
    getWarsawTimezone() {
      const offset = dayjs(this.effectiveReferenceDate)
        .tz(WARSAW_TIMEZONE)
        .utcOffset()
      const hr = `${(offset / 60) ^ 0}:${
        offset % 60 === 0 ? "00" : Math.abs(offset % 60)
      }`
      return {
        value: WARSAW_TIMEZONE,
        label: "Warszawa",
        gmtString: `(GMT${hr.includes("-") ? hr : `+${hr}`})`,
        offset,
      }
    },
    /** Saves Warsaw to localStorage (read by date utils) and emits it */
    applyWarsaw() {
      const tz = this.getWarsawTimezone()
      try {
        localStorage["timezone"] = JSON.stringify(tz)
      } catch (e) {}
      if (
        this.value?.value !== tz.value ||
        this.value?.offset !== tz.offset
      ) {
        this.$emit("input", tz)
      }
    },
  },

  watch: {
    referenceDate() {
      this.applyWarsaw()
    },
    value(val) {
      if (val?.value !== WARSAW_TIMEZONE) this.applyWarsaw()
    },
  },
}
</script>
