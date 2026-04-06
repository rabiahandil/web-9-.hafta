import { ObjectType, Field, Int, ID } from '@nestjs/graphql';
import { UserType } from '../../users/entities/user.entity';

@ObjectType()
export class EventType {
  @Field(() => ID)
  id: number;

  @Field()
  title: string;

  @Field({ nullable: true })
  description?: string;

  @Field()
  category: string;

  @Field()
  city: string;

  @Field()
  date: Date;

  @Field(() => Int)
  maxParticipants: number;

  @Field(() => [UserType], { nullable: 'itemsAndList' })
  participants?: UserType[];
}
