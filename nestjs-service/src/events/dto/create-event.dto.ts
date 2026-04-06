import { IsString, IsNotEmpty, IsInt, IsDateString, IsOptional, Min } from 'class-validator';

export class CreateEventDto {
  @IsString()
  @IsNotEmpty()
  title: string;

  @IsString()
  @IsOptional()
  description?: string;

  @IsString()
  @IsNotEmpty()
  category: string;

  @IsString()
  @IsNotEmpty()
  city: string;

  @IsDateString()
  @IsNotEmpty()
  date: string;

  @IsInt()
  @Min(1)
  maxParticipants: number;
}
