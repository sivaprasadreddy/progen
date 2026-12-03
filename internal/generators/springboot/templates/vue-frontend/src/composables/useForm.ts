import { computed, ref, type Ref } from 'vue';
import { runValidators, type ValidationErrors, type Validator } from '../utils/validators';
import {
  getFieldErrorMessage,
  getFormErrorMessage,
  type ErrorMessageMap,
} from '../utils/formErrors';

type FieldValues = Record<string, string>;

export interface UseFormOptions<T extends FieldValues> {
  initialValues: T;
  validators?: Partial<Record<keyof T, Validator[]>>;
  /** Form-level validator, e.g. to check that two fields match. */
  formValidator?: (values: T) => ValidationErrors | null;
}

/**
 * Lightweight form state management with field and form-level validation.
 * Errors are only surfaced for touched fields, mirroring Angular reactive forms.
 * Bind inputs with `v-model="values.field"` and `@blur="touch('field')"`.
 */
export function useForm<T extends FieldValues>({
  initialValues,
  validators = {},
  formValidator,
}: UseFormOptions<T>) {
  const values = ref({ ...initialValues }) as Ref<T>;
  const touched = ref({}) as Ref<Partial<Record<keyof T, boolean>>>;

  const fieldErrors = computed(() => {
    const errors: Partial<Record<keyof T, ValidationErrors | null>> = {};
    (Object.keys(values.value) as (keyof T)[]).forEach((name) => {
      errors[name] = runValidators(values.value[name], validators[name]);
    });
    return errors;
  });
  const formErrors = computed(() => formValidator?.(values.value) ?? null);

  const isValid = computed(
    () =>
      Object.values(fieldErrors.value).every((errors) => errors === null) &&
      formErrors.value === null,
  );

  const anyFieldTouched = computed(() => Object.values(touched.value).some(Boolean));

  const touch = (name: keyof T) => {
    touched.value = { ...touched.value, [name]: true };
  };

  const markAllAsTouched = () => {
    const all: Partial<Record<keyof T, boolean>> = {};
    (Object.keys(values.value) as (keyof T)[]).forEach((name) => {
      all[name] = true;
    });
    touched.value = all;
  };

  const reset = (nextValues: T) => {
    values.value = { ...nextValues };
    touched.value = {};
  };

  const getFieldError = (name: keyof T, customMessages?: ErrorMessageMap): string | null =>
    getFieldErrorMessage(
      fieldErrors.value[name],
      !!touched.value[name],
      String(name),
      customMessages,
    );

  const getFormError = (errorKey: string, customMessage?: string): string | null =>
    getFormErrorMessage(formErrors.value, errorKey, anyFieldTouched.value, customMessage);

  return {
    values,
    touched,
    isValid,
    touch,
    markAllAsTouched,
    reset,
    getFieldError,
    getFormError,
  };
}
