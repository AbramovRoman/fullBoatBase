import { useForm } from 'react-hook-form';
import { api } from '../../api';
import type { LaunchForm, Session } from '../../types';

type LaunchModalProps = {
  session: Session;
  onClose: () => void;
  onDone: () => void;
};

export function LaunchModal({ session, onClose, onDone }: LaunchModalProps) {
  const { register, handleSubmit, formState } = useForm<LaunchForm>({
    defaultValues: {
      state_number: session.state_number,
      trailer_number: '76',
      return_time: '13:40',
      return_date: '2026-12-06',
      swimming_area: 'КАЗАЧИЙ',
    },
  });

  const submit = handleSubmit(async (values) => {
    await api.launch(values);
    onDone();
  });

  return (
    <div className="modalOverlay" onMouseDown={onClose}>
      <form
        className="orangeModal formModal"
        onMouseDown={(event) => event.stopPropagation()}
        onSubmit={submit}
      >
        <button type="button" className="close" aria-label="Закрыть" onClick={onClose}>
          x
        </button>
        <label>
          ВРЕМЯ ВОЗВРАЩЕНИЯ
          <input type="time" {...register('return_time', { required: true })} />
        </label>
        <label>
          ДАТА ВОЗВРАЩЕНИЯ
          <input type="date" {...register('return_date', { required: true })} />
        </label>
        <label>
          РАЙОН ПЛАВАНИЯ
          <input {...register('swimming_area', { required: true })} />
        </label>
        <input type="hidden" {...register('state_number')} />
        <label>
          НОМЕР ПРИЦЕПА
          <input {...register('trailer_number', { required: true })} />
        </label>
        {Object.keys(formState.errors).length > 0 && <small>Заполните все поля</small>}
        <button className="blackButton" type="submit">
          СОЗДАТЬ
        </button>
      </form>
    </div>
  );
}
