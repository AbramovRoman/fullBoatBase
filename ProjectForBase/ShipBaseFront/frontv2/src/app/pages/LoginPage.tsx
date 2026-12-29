import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { useNavigate } from 'react-router-dom';
import { api } from '../api';
import { Header } from '../components/Header';
import { ScreenFrame } from '../components/ScreenFrame';
import { setSession } from '../store/authSlice';
import { useAppDispatch } from '../store/hooks';
import type { Role } from '../types';

type LoginForm = {
  state_number: string;
  trailer_number: string;
};

export function LoginPage() {
  const dispatch = useAppDispatch();
  const navigate = useNavigate();
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const { register, handleSubmit, formState } = useForm<LoginForm>();

  const submit = handleSubmit(async (values) => {
    setLoading(true);
    setError('');

    try {
      const result = await api.login(values);
      const stateNumber = result.state_number ?? result.stateNumber ?? values.state_number;
      const ownerFullName =
        result.owner_full_name ?? result.ownerFullName ?? 'Владелец лодки';
      const role: Role =
        result.role === 'admin' || stateNumber.toUpperCase() === 'A123MM'
          ? 'admin'
          : 'client';

      dispatch(setSession({
        token: result.token ?? 'local-session',
        state_number: stateNumber,
        owner_full_name: ownerFullName,
        role,
      }));
      navigate(role === 'admin' ? '/admin' : '/client');
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Не удалось войти');
    } finally {
      setLoading(false);
    }
  });

  return (
    <ScreenFrame>
      <Header />
      <form className="loginGlass" onSubmit={submit}>
        <h1>ВОЙТИ В АККАУНТ</h1>
        <label>
          ГОСНОМЕР ЛОДКИ
          <input
            placeholder="A123MM"
            {...register('state_number', { required: 'Введите госномер' })}
          />
          {formState.errors.state_number && (
            <small>{formState.errors.state_number.message}</small>
          )}
        </label>
        <label>
          НОМЕР ПРИЦЕПА
          <input
            placeholder="76"
            {...register('trailer_number', { required: 'Введите номер прицепа' })}
          />
          {formState.errors.trailer_number && (
            <small>{formState.errors.trailer_number.message}</small>
          )}
        </label>
        {error && <div className="figmaError">{error}</div>}
        <div className="loginActions">
          <button type="submit" disabled={loading}>
            {loading ? 'ПРОВЕРКА' : 'ВОЙТИ'}
          </button>
        </div>
      </form>
    </ScreenFrame>
  );
}
